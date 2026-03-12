// Copyright 2026 ByteDance
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package main implements a small GC-stress playground service.
//
// At startup the program builds a random graph that is kept alive on the
// heap, and each HTTP /ping request allocates an additional large int slice
// to put sustained pressure on the Go garbage collector.
// Metrics from the Go runtime and a custom GC throughput metric are exposed
// via a Prometheus /metrics endpoint, while a Hertz-based HTTP server
// exposes the /ping endpoint used to trigger allocations.
// Typical usage: in this directory run `go mod init <module>` and `go mod tidy`,
// then start the program with `go run .` or build it with `go build`.
// Endpoints: Hertz listens on 0.0.0.0:8888 for GET /ping; Prometheus metrics
// are served on 0.0.0.0:8080 at path /metrics.
// Resource caveat: TargetHeapBytes and the allocations in memoryAllocate create
// a large and long-lived heap footprint; avoid running with default settings
// on production or resource-constrained machines.
package main

import (
	"context"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"

	gcadaptive "github.com/bytedance/gc-adaptive"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Configuration constants controlling graph size, per-node payload and
// random edge fan-out; they directly affect GC pressure and heap usage.
const (
	// WithAliveNodes controls whether a heap-resident node graph is built
	// during init; when enabled the process starts with an existing heap load.
	WithAliveNodes = true
	// NodePayloadSize is the payload size in bytes attached to each node,
	// used to create evenly sized heap objects.
	NodePayloadSize = 256 // payload per node
	// TargetHeapBytes is the approximate heap budget for the graph payloads
	// and controls the overall long-lived memory footprint.
	TargetHeapBytes = 1024 * 1024 * 1024 / 16
	// MaxEdges is the upper bound on the number of outgoing edges per node;
	// larger values produce denser graphs and more complex reference patterns.
	MaxEdges = 8
)

// Node represents a single node in the heap-resident graph used to create
// complex object graphs and keep data alive for GC pressure experiments.
type Node struct {
	// ID is a monotonically increasing identifier used for debugging and as
	// the key in the Index map.
	ID int
	// Payload is a fixed-size byte slice hanging off the node, directly
	// consuming heap space and contributing to GC load.
	Payload []byte
	// Edges stores randomly chosen outgoing edges from this node, forming a
	// non-tree graph structure.
	Edges []*Node
	// Index provides an extra ID -> *Node mapping, intentionally adding
	// additional references and lookup capability and increasing GC scan work.
	Index map[int]*Node
}

// roots holds all constructed root nodes so that the entire graph remains
// reachable and alive for the GC.
var roots []*Node

// newNode allocates and initializes a Node with pre-sized payload and edge
// capacity so that both the node and its payload live on the heap.
func newNode(id int) *Node {
	return &Node{
		ID:      id,
		Payload: make([]byte, NodePayloadSize),
		Edges:   make([]*Node, 0, MaxEdges),
		Index:   make(map[int]*Node),
	}
}

// buildGraph incrementally constructs nodes and random edges until the
// accumulated payload size reaches TargetHeapBytes.
// It is called from init to build a long-lived heap-resident graph at
// process startup.
func buildGraph() {
	var allocated int64 // total payload bytes allocated, approximating heap usage.
	id := 0             // monotonically increasing node ID.
	for allocated < TargetHeapBytes {
		n := newNode(id)
		id++
		if len(roots) > 0 {
			edgeCount := rand.Intn(MaxEdges) // pick [0, MaxEdges) random outgoing edges for this node.
			for i := 0; i < edgeCount; i++ {
				target := roots[rand.Intn(len(roots))] // choose a random existing node as the edge target.
				n.Edges = append(n.Edges, target)
				n.Index[target.ID] = target // also record the edge in the ID -> Node index.
			}
		}
		roots = append(roots, n)            // keep the new node as a root so its reachable subgraph stays alive.
		allocated += int64(NodePayloadSize) // approximate heap usage by aggregating payload size.
	} // simple startup log to indicate graph construction has finished.
}

// GCRuntimeCollector exposes GC adaptive throughput metrics from
// runtime/metrics as Prometheus metrics.
type GCRuntimeCollector struct {
	// throughputDesc describes the go_gc_adaptive_throughput_percent metric.
	throughputDesc *prometheus.Desc
}

// NewGCRuntimeCollector creates a GCRuntimeCollector that maps the
// GC adaptive throughput percentage into a Prometheus metric.
func NewGCRuntimeCollector() *GCRuntimeCollector {
	return &GCRuntimeCollector{
		throughputDesc: prometheus.NewDesc(
			"go_gc_adaptive_throughput_percent",
			"GC adaptive throughput target (percent)",
			nil, nil,
		),
	}
}

// Describe sends the metric descriptions used by this collector to the
// Prometheus registry.
func (c *GCRuntimeCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.throughputDesc
}

// Collect reads GC throughput samples from runtime/metrics and sends the
// corresponding Prometheus metrics.
func (c *GCRuntimeCollector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(
		c.throughputDesc,
		prometheus.GaugeValue,
		gcadaptive.GetGCThroughputRatio(), // this metric is exposed as a floating-point percentage.
	)
}

// cnt counts how many times memoryAllocate has been called; it is an atomic
// counter so it is safe to use from concurrent requests.
var cnt atomic.Uint64

// memoryAllocate simulates a relatively heavy heap allocation by creating
// an int slice of random length and returning it.
// The returned slice is included in the HTTP response so it escapes to the
// heap and contributes to sustained GC pressure.
func memoryAllocate() interface{} {
	cnt.Add(1) // use an atomic counter to safely track calls from concurrent handlers.
	if cnt.Load()%1000 == 0 {
		// fmt.Println("handled:", cnt.Load()) // enable for debugging to log every 1000 handled calls.
	}
	size := rand.Intn(9001) + 70000 // random slice length in [70000, 79000] to keep allocations large.
	return make([]int, size)        // return the newly allocated slice so it becomes part of the response.
}

// registerPrometheusMetrics creates a dedicated Prometheus registry, registers
// Go runtime, process, and custom GC metrics, and exposes them on :8080 at
// the /metrics HTTP endpoint.
// The HTTP server is started in a separate goroutine; if ListenAndServe
// fails, log.Fatal is used so the process terminates immediately.
func registerPrometheusMetrics() {
	// register prometheus metrics
	reg := prometheus.NewRegistry() // create an isolated registry instead of using the global default.
	reg.MustRegister(
		collectors.NewGoCollector(),                                       // Go runtime metrics.
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), // process-level metrics (CPU, memory, etc.).
		NewGCRuntimeCollector(),                                           // custom GC adaptive throughput collector.
	)
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{})) // bind /metrics to the Prometheus handler.
	// export prometheus metrics
	go func() {
		log.Fatal(http.ListenAndServe(":8080", mux)) // ListenAndServe blocks; Fatal logs the error and exits on failure.
	}()
}

// startHertzServer creates and starts a Hertz HTTP server that exposes a
// GET /ping endpoint used to trigger heap allocations.
// By default Hertz listens on :8888; the server is run via Spin in a
// separate goroutine so that the main goroutine can continue to handle
// shutdown logic.
func startHertzServer() *server.Hertz {
	// create Hertz server
	h := server.Default() // create the server with Hertz default configuration.
	// define routes
	h.GET("/ping", func(ctx context.Context, c *app.RequestContext) {
		// Each /ping request triggers memoryAllocate, both returning data to
		// the client and creating additional GC pressure.
		c.JSON(consts.StatusOK, utils.H{"message": "pong", "data": memoryAllocate()})
	})
	// start Hertz server
	go func() {
		h.Spin() // run server in a Goroutine and block there while serving requests.
	}()
	return h
}

// shutdownHertzServer waits for termination signals and then gracefully
// shuts down the given Hertz server.
func shutdownHertzServer(h *server.Hertz) {
	// wait for signal to exit
	quit := make(chan os.Signal, 1)                      // buffered channel to avoid losing signals.
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // listen for Ctrl+C (SIGINT) and kill (SIGTERM)
	// block until a signal is received
	_ = <-quit
	h.Shutdown(context.Background()) // initiate Hertz graceful shutdown with a background context.
}

// init builds the long-lived heap graph before main runs when
// WithAliveNodes is set to true.
func init() {
	if WithAliveNodes {
		buildGraph()
	}
	hlog.SetLevel(hlog.LevelError)
}

// main is the program entry point: it first registers Prometheus metrics
// and starts the /metrics HTTP server, then starts the Hertz HTTP server
// and finally waits for a termination signal to shut it down gracefully.
func main() {
	// register prometheus metrics
	registerPrometheusMetrics()
	// start Hertz server
	h := startHertzServer()
	// shutdown Hertz server gracefully
	shutdownHertzServer(h)
}
