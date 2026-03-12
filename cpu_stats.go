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

import "sync/atomic"

// cpuStatsGC holds extended CPU statistics for GC throughput calculations.
// include gc overhead and gc/(gc+app) cpu fraction.
const (
	// Alpha value for exponential moving average (EMA) in throughput calculation
	gcThroughputEMAAlpha = 0.4
	// IdleMarkTime impact factor
	gcIdleMarkTimeFactor = 2
)

var cpuStatusStats cpuStatsGC = newCpuStatusGC()

func newCpuStatusGC() cpuStatsGC {
	var c cpuStatsGC
	c.gcThroughputRatioEMA.Store(float64(c.gcThroughputRatio))
	c.gcCpuFractionShortTermEMA.Store(float64(c.gcCpuFractionShortTerm))
	return c
}

type cpuStatsGC struct {
	// Indicates whether the accumulated time has been initialized.
	accumTimeInitialized bool
	// Actual CPU resource ratio used by the application compared to process CPU resources.
	gcThroughputRatio float64
	// Exponential moving average (EMA) ratio of GC CPU time to process CPU time.
	gcThroughputRatioEMA   atomic.Value
	gcCpuFractionShortTerm float64
	// Exponential moving average (EMA) ratio of GC CPU time to total CPU time.
	gcCpuFractionShortTermEMA atomic.Value
	// Accumulated time spent until the previous GC cycle.
	prevAccumMarkIdleTime float64
	prevAccumGCTime       float64
	prevAccumUserTime     float64
	prevAccumScavTime     float64
	prevAccumTotalTime    float64
}

// emaSmoothing applies an exponential moving average (EMA) update.
// first parameter is the high value, second parameter is the light value.
// Returns:
//   - The updated EMA value.
func emaSmoothing(highValue, lightValue float64) float64 {
	if gcThroughputEMAAlpha < 0.5 {
		return lightValue*gcThroughputEMAAlpha + (1.0-gcThroughputEMAAlpha)*highValue
	} else {
		return highValue*gcThroughputEMAAlpha + (1.0-gcThroughputEMAAlpha)*lightValue
	}
}

func computeGCThroughput(userTime, totalTime float64) float64 {
	return max(min(userTime*100.0/totalTime, 100.0), 0.0)
}

// computeGCThroughput calculates the Garbage Collection (GC) throughput as a percentage.
//
// GC throughput is defined as the proportion of time spent executing user code
// relative to the total time, including user execution time, GC time, and memory scavenging time.
//
// Formula:
//
//	GC Throughput = (User Time / (User Time + GC Time + Scavenge Time + Alpha * Idle Mark Time)) * 100
//	GC CPU Fraction (Short Term) = ((GC Time + Idle Mark Time) / Total Time) * 100
//
// Where:
// - userTime: Time spent executing user code.
// - gcTime: Time spent running the garbage collector.
// - scavengeTime: Time spent in memory scavenging.
// - totalTime: Total elapsed time.
// - The result is capped at 100.0% to prevent any overflow due to precision errors.
func (c *cpuStatsGC) computeGCThroughput(sample metricsSample) {
	if c.accumTimeInitialized {
		// Exclude part of idle CPU time from the GC time calculation.
		// To balance the relationship between actual GC throughput and business CPU utilization,
		// the factor of GC idle mark time is also taken into account.
		gcIdleTime := sample.cpuGCMarkIdle - c.prevAccumMarkIdleTime
		gcTime := sample.cpuGCTotal - c.prevAccumGCTime - gcIdleTime
		userTime := sample.cpuUser - c.prevAccumUserTime
		scavengeTime := sample.cpuScavenge - c.prevAccumScavTime
		totalTime := sample.cpuTotal - c.prevAccumTotalTime
		c.gcThroughputRatio = computeGCThroughput(userTime, gcTime+userTime+scavengeTime+gcIdleTime/gcIdleMarkTimeFactor)
		c.gcThroughputRatioEMA.Store(emaSmoothing(c.gcThroughputRatio, c.gcThroughputRatioEMA.Load().(float64)))
		// Here we will take gcIdleTime into account to calculate short-term GC CPU fraction.
		c.gcCpuFractionShortTerm = computeGCThroughput(gcTime+gcIdleTime+scavengeTime, totalTime)
		// Here we use memstats.gc_cpu_fraction to make gcCpuFractionShortTermEMA be more smooth.
		gc_cpu_fraction := (sample.cpuGCTotal - sample.cpuGCMarkIdle) / sample.cpuTotal
		c.gcCpuFractionShortTermEMA.Store(emaSmoothing(c.gcCpuFractionShortTerm, gc_cpu_fraction*100.0))
	}
	c.prevAccumMarkIdleTime = sample.cpuGCMarkIdle
	c.prevAccumGCTime = sample.cpuGCTotal
	c.prevAccumUserTime = sample.cpuUser
	c.prevAccumScavTime = sample.cpuScavenge
	c.prevAccumTotalTime = sample.cpuTotal
	c.accumTimeInitialized = true
}

// GetGCThroughputRatio returns the current GC throughput ratio.
func GetGCThroughputRatio() float64 {
	return cpuStatusStats.gcThroughputRatioEMA.Load().(float64)
}

// GetGCCpuFraction returns the current GC CPU fraction (short-term EMA).
func GetGCCpuFraction() float64 {
	return cpuStatusStats.gcCpuFractionShortTermEMA.Load().(float64)
}
