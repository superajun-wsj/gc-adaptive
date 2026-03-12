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

import "time"

const (
	// Number of GC cycles after which GC is considered stable
	gcStableCycleThreshold = 30
	// Duration (in seconds) after which GC is considered stable
	gcStableTimeThreshold = 30 * time.Second // seconds
	// Number of recent GC cycles to cache for heap alive size
	gcHeapAliveCacheSize = 10
	// Standard deviation ratio threshold square for heap alive size
	gcHeapAliveStdDevThresholdSquared = 0.15 * 0.15
)

type gcState struct {
	// Indicates whether GC has reached a steady state, enabling GC throughput control.
	gcStable bool
	// Index to track the position in the heap alive cache.
	index int
	// Cache of recent heap alive sizes.
	heapAliveCache [gcHeapAliveCacheSize]uint64
	// Timestamp of application startup.
	startupTimestamp time.Time
}

var gcStateInstance gcState = gcState{startupTimestamp: time.Now()}

// checkGCStability checks if the GC has reached a stable state based on multiple conditions:
// 1. GC enters a steady state after a certain number of GC cycles (e.g., 30 cycles).
// 2. GC enters a steady state if the GC has been running for a sufficient amount of time (e.g., 30 seconds).
func (c *gcState) checkGCStability(sample timedMetricsSample) bool {
	if !c.gcStable {
		// Check if the GC has completed enough cycles or has run for enough time to be considered stable
		if sample.gcCyclesTotal > gcStableCycleThreshold || sample.time.Sub(c.startupTimestamp) > gcStableTimeThreshold {
			c.gcStable = true
		} else {
			// Check if the heap alive size has stabilized over recent cycles
			c.heapAliveCache[c.index] = sample.heapLive
			c.index = (c.index + 1) % gcHeapAliveCacheSize
			if c.heapAliveCacheValidCount() == gcHeapAliveCacheSize && c.heapAliveStdDevRatioSquared() < gcHeapAliveStdDevThresholdSquared {
				c.gcStable = true
			}
		}
	}
	return c.gcStable
}

// heapAliveStdDevRatioSquared calculates the square of the standard deviation ratio
// for the heap alive size over the recent GC cycles.
func (c *gcState) heapAliveStdDevRatioSquared() float64 {
	var sum uint64
	// Calculate the sum of all heap alive sizes in the cache
	for _, v := range c.heapAliveCache {
		sum += v
	}

	// Calculate the mean of heap alive sizes
	mean := float64(sum) / float64(len(c.heapAliveCache))

	var sumOfSquares float64
	// Calculate the variance
	for _, v := range c.heapAliveCache {
		sumOfSquares += (float64(v) - mean) * (float64(v) - mean)
	}

	// Return the squared standard deviation ratio: (variance / mean^2)
	return (sumOfSquares / float64(len(c.heapAliveCache))) / (mean * mean)
}

// heapAliveCacheValidCount returns the count of valid heap alive sizes in the cache.
// A valid size is one that is greater than zero.
func (c *gcState) heapAliveCacheValidCount() (count int32) {
	for _, v := range c.heapAliveCache {
		if v > 0 {
			count++
		}
	}
	return
}
