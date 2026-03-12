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

package gcadaptive

import (
	"math"
	"runtime/metrics"
	"time"
)

const (
	sampleGCCyclesAutomatic = iota
	sampleGCCyclesForced
	sampleGCCyclesTotal
	sampleGOGC
	sampleHeapLive
	sampleHeapGoal
	sampleMemLimit
	sampleCPUUser
	sampleCPUTotal
	sampleCPUGCMarkIdle
	sampleCPUGCTotal
	sampleCPUScavenge
)

var samples = []metrics.Sample{
	{Name: "/gc/cycles/automatic:gc-cycles"},
	{Name: "/gc/cycles/forced:gc-cycles"},
	{Name: "/gc/cycles/total:gc-cycles"},
	{Name: "/gc/gogc:percent"},
	{Name: "/gc/heap/live:bytes"},
	{Name: "/gc/heap/goal:bytes"},
	{Name: "/gc/gomemlimit:bytes"},
	{Name: "/cpu/classes/user:cpu-seconds"},
	{Name: "/cpu/classes/total:cpu-seconds"},
	{Name: "/cpu/classes/gc/mark/idle:cpu-seconds"},
	{Name: "/cpu/classes/gc/total:cpu-seconds"},
	{Name: "/cpu/classes/scavenge/total:cpu-seconds"},
}

type metricsSample struct {
	// GC cycles
	gcCyclesAutomatic uint64 // /gc/cycles/automatic:gc-cycles
	gcCyclesForced    uint64 // /gc/cycles/forced:gc-cycles
	gcCyclesTotal     uint64 // /gc/cycles/total:gc-cycles

	// GC configuration
	gogc     uint64 // /gc/gogc:percent
	heapLive uint64 // /gc/heap/live:bytes
	heapGoal uint64 // /gc/heap/goal:bytes
	memLimit uint64 // /gc/gomemlimit:bytes

	// CPU usage
	cpuUser       float64 // /cpu/classes/user:cpu-seconds
	cpuTotal      float64 // /cpu/classes/total:cpu-seconds
	cpuGCMarkIdle float64 // /cpu/classes/gc/mark/idle:cpu-seconds
	cpuGCTotal    float64 // /cpu/classes/gc/total:cpu-seconds
	cpuScavenge   float64 // /cpu/classes/scavenge/total:cpu-seconds
}

type timedMetricsSample struct {
	metricsSample
	time time.Time
}

func formatGOGCValue(gogc uint64) int32 {
	if gogc == math.MaxUint64 {
		return -1
	}
	return int32(gogc)
}

func newMetricsSample() timedMetricsSample {
	// Read the current metrics values into the samples slice.
	metrics.Read(samples)
	return timedMetricsSample{
		metricsSample: metricsSample{
			gcCyclesAutomatic: samples[sampleGCCyclesAutomatic].Value.Uint64(),
			gcCyclesForced:    samples[sampleGCCyclesForced].Value.Uint64(),
			gcCyclesTotal:     samples[sampleGCCyclesTotal].Value.Uint64(),
			gogc:              samples[sampleGOGC].Value.Uint64(),
			heapLive:          samples[sampleHeapLive].Value.Uint64(),
			heapGoal:          samples[sampleHeapGoal].Value.Uint64(),
			memLimit:          samples[sampleMemLimit].Value.Uint64(),
			cpuUser:           samples[sampleCPUUser].Value.Float64(),
			cpuTotal:          samples[sampleCPUTotal].Value.Float64(),
			cpuGCMarkIdle:     samples[sampleCPUGCMarkIdle].Value.Float64(),
			cpuGCTotal:        samples[sampleCPUGCTotal].Value.Float64(),
			cpuScavenge:       samples[sampleCPUScavenge].Value.Float64(),
		},
		time: time.Now(),
	}
}
