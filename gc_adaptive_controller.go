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
	"os"
	"runtime/debug"
	"strconv"
	"time"
)

const (
	// Default metrics read period and GOGC adjustment period in milliseconds
	adjustmentDefaultIntervalMs = 200 * time.Millisecond
	periodicGCIntervalThreshold = 2 * time.Minute
	periodicGCIntervalTolerance = adjustmentDefaultIntervalMs * 4
)

const (
	// Allowable error margin for GC throughput, within -0.75% ~ +0.75%
	gcThroughputTolerance = 0.0075
	// Minimum step size for GOGC adjustment (10%)
	minGOGCAdjustmentStep = 0.1
	// Maximum step size for GOGC adjustment (40%)
	maxGOGCAdjustmentStep = 0.4
	// Default goal for GC throughput (95%)
	gcThroughputDefaultGoal = 95.0
	// Default lower GC throughput for adaptive adjustment (0.7 * gcThroughputDefaultGoal)
	gcThroughputDefaultGoalAlpha = 0.7
	// Base value for GC throughput delta calculation
	gcThroughputDeltaBase = 30.0
	// Default GOGC value when GOGC is set as off or -1.
	defaultGCPercent = int32(100 * 1)
	// Lower limit for GOGC (30), maybe some works with large alive heap size.
	gcGOGCDefaultLowerLimit = int32(30)
)

type gcTriggerKind uint8

func (k gcTriggerKind) String() string {
	switch k {
	case gcTriggerHeap:
		return "gcTriggerHeap"
	case gcTriggerTime:
		return "gcTriggerTime"
	case gcTriggerCycle:
		return "gcTriggerCycle"
	default:
		return "unknown"
	}
}

const (
	gcTriggerHeap gcTriggerKind = iota
	gcTriggerTime
	gcTriggerCycle
)

func determineGCType(newSample, preSample timedMetricsSample) gcTriggerKind {
	if (newSample.gcCyclesTotal - preSample.gcCyclesTotal) == (newSample.gcCyclesForced - preSample.gcCyclesForced) {
		return gcTriggerCycle
	} else if (newSample.gcCyclesTotal-preSample.gcCyclesTotal == 1) &&
		(newSample.time.Sub(preSample.time) > (periodicGCIntervalThreshold - periodicGCIntervalTolerance)) {
		return gcTriggerTime
	} else {
		return gcTriggerHeap
	}
}

var adjustmentIntervalMs = adjustmentDefaultIntervalMs

func isValidThpRatio[T int32 | float64](thp T) bool {
	return thp > 0 && thp <= 100
}

// int64(max) > int64(min)
func isValidThpRatioRange(max, min float64) bool {
	if isValidThpRatio(min) && isValidThpRatio(max) && int64(max) > int64(min) {
		return true
	}
	return false
}

// gcAdaptiveControllerState represents the state of the GC adaptive controller.
var gcAdaptiveController gcAdaptiveControllerState

type gcAdaptiveControllerState struct {
	// Indicates whether the GC adaptive controller is enabled.
	gcAdaptiveEnabled bool

	// Backup of initial GOGC at startup.
	initialGCPercent int32
	// Backup of GOMEMLIMIT at startup.
	initialMemoryLimit int64

	// gcGOGCUpperLimit defines the upper limit for GOGC.
	// gcGOGCUpperLimit is set to the env GOGC at startup.
	gcGOGCUpperLimit int32
	// gcGOGCLowerLimit defines the lower limit for GOGC.
	// gcGOGCLowerLimit is set as gcGOGCDefaultLowerLimit if it's < env GOGC.
	// gcGOGCLowerLimit is set as env GOGC if gcGOGCDefaultLowerLimit > env GOGC.
	gcGOGCLowerLimit int32

	// The range of upper and lower bounds for GC throughput goal.
	gcThroughputGoalRangeUpper float64
	gcThroughputGoalRangeLower float64
	// gcThroughputGoalRangeAlpha could be set by GOGCTHPRATIOALPHA,
	// it's used to calculate the lower bound from the upper bound for GC throughput goal.
	gcThroughputGoalRangeAlpha float64
	// Expected proportion of CPU resources allocated for actual application processing
	// relative to the total CPU resources over a period. Default is 95.
	gcThroughputGoal float64
	// Latest GC throughput goal, it may be updated in runtime.
	latestGcThroughputGoal float64
	upperBoundGoal         float64
	lowerBoundGoal         float64
}

// init initializes the state of the GC adaptive controller with the given parameters.
// It sets up initial GC percent, throughput goal, memory limit, and calculates
// the upper and lower bounds of the throughput ratio based on the given parameters.
func (c *gcAdaptiveControllerState) init(gcPercent int32, gcUpperLimit int32, memoryLimit int64,
	gcThroughputRatioGoal int32, gcThroughputRatioAlpha float64) {
	// Store the initial value of GOGC and memory limit
	// Set the initial GC throughput ratio goal
	c.initialGCPercent,
		c.initialMemoryLimit,
		c.gcThroughputGoal,
		c.gcThroughputGoalRangeUpper,
		c.gcThroughputGoalRangeLower,
		c.gcThroughputGoalRangeAlpha =
		gcPercent,
		memoryLimit,
		float64(gcThroughputRatioGoal),
		float64(gcThroughputRatioGoal),
		float64(gcThroughputRatioGoal)*gcThroughputRatioAlpha,
		gcThroughputRatioAlpha

	// Calculate the upper and lower bounds for the throughput ratio goal
	// The upper bound is the goal plus the error margin, capped at 100%.
	// The lower bound is the goal minus the error margin, capped at 10%.
	c.upperBoundGoal = min(c.gcThroughputGoal*(1.0+gcThroughputTolerance), 100.0)
	c.lowerBoundGoal = max(c.gcThroughputGoal*(1.0-gcThroughputTolerance), 10.0)
	c.latestGcThroughputGoal = c.gcThroughputGoal

	// Store the upper limit for GOGC
	if gcPercent < 0 {
		// If GC is disabled but we're running a forced GC,
		// act like GOGC is huge for the below calculations.
		c.gcGOGCUpperLimit = 100000
		c.gcGOGCLowerLimit = gcGOGCDefaultLowerLimit
	} else {
		c.gcGOGCUpperLimit = gcPercent
		c.gcGOGCLowerLimit = min(gcPercent, gcGOGCDefaultLowerLimit)
	}
	// If GOGCUPPERLIMIT is set, update the upper limit for GOGC.
	if gcUpperLimit > 0 {
		c.gcGOGCUpperLimit = gcUpperLimit
		c.gcGOGCLowerLimit = min(c.gcGOGCUpperLimit, c.gcGOGCLowerLimit)
	}
}

// Update GC Throughput and Bound when gcThroughputGoal is changed.
func (c *gcAdaptiveControllerState) gcThroughputGoalUpdate() {
	// First compute the new gcThroughputGoal based on gc cpu fraction.
	// If gcThroughputGoalRangeUpper == gcThroughputGoalRangeLower, it means a fixed gcThroughputGoal is set,
	// so skip the compute step.
	if isValidThpRatioRange(c.gcThroughputGoalRangeUpper, c.gcThroughputGoalRangeLower) {
		c.latestGcThroughputGoal = computeGCThroughputGoal(cpuStatusStats.gcCpuFractionShortTermEMA.Load().(float64),
			c.gcThroughputGoalRangeUpper,
			c.gcThroughputGoalRangeLower)
	}
	// Then update gcThroughputGoal and its bounds if it has changed.
	if c.latestGcThroughputGoal != c.gcThroughputGoal && isValidThpRatio(c.latestGcThroughputGoal) {
		c.gcThroughputGoal = c.latestGcThroughputGoal
		c.upperBoundGoal = min(c.gcThroughputGoal*(1.0+gcThroughputTolerance), 100.0)
		c.lowerBoundGoal = max(c.gcThroughputGoal*(1.0-gcThroughputTolerance), 10.0)
	}
}

// estimateMaxGOGC estimates the upper bound for GOGC based on memory limits.
//
// If GOMEMLIMIT is set, this function calculates a reasonable GOGC limit
// using the difference between the memory limit heap goal and the current
// live heap size. If no memory limit is set, it returns the predefined upper
// threshold (`gcGOGCUpperLimit`).
//
// This function ensures that division by zero is avoided when computing the
// ratio of heap growth.
//
// Returns:
//   - An estimated GOGC value within a valid range.
func (c *gcAdaptiveControllerState) estimateMaxGOGC(sample metricsSample) int32 {
	if sample.memLimit != math.MaxInt64 {
		heapMemLimit := sample.memLimit
		heapMarkedLive := sample.heapLive
		if heapMarkedLive > 0 {
			if heapMemLimit > heapMarkedLive {
				return max(int32(float64(heapMemLimit-heapMarkedLive)*100.0/float64(heapMarkedLive)), c.gcGOGCLowerLimit)
			} else {
				return c.gcGOGCLowerLimit
			}
		}
	}
	return c.gcGOGCUpperLimit
}

// boundGCPercent ensures that the given gcPercent value is within a valid range.
// It limits gcPercent to be between the estimated maximum GOGC value and the lower GOGC limit.
func (c *gcAdaptiveControllerState) boundGCPercent(gcPercent int32, sample metricsSample) int32 {
	return max(min(gcPercent, c.estimateMaxGOGC(sample)), c.gcGOGCLowerLimit)
}

// adaptGCThroughputPolicy calculates the current GC cycle's throughput and adjusts GOGC.
// It uses CPU statistics to determine the GC time, user time, and other related times,
// and then computes the GC throughput ratio. If the GC is stable, it adjusts the GOGC
// value based on the current throughput.
func (c *gcAdaptiveControllerState) adaptGCThroughputPolicy(sample timedMetricsSample, gcKind gcTriggerKind) {
	// Check if GC adaptive control is enabled
	if !gcAdaptiveController.gcAdaptiveEnabled {
		return
	}
	// Check if GC has reached a stable state, if not, skip adjustment.
	if !gcStateInstance.checkGCStability(sample) {
		return
	}
	// If GC is stable and user hasn't forced the update, adjust GOGC.
	// adaptGOGCPolicy dynamically adjusts the GOGC value based on the GC throughput policy.
	// If the throughput exceeds the upper bound, GOGC is decreased; if it is below the lower bound, GOGC is increased.
	// This function uses a predefined policy for adjusting GOGC based on throughput ratios.
	// Update GC throughput goal and bounds.
	c.gcThroughputGoalUpdate()
	// Initial GC percent from the gcController
	currentGCPercent := int32(sample.gogc)
	gcPercent := currentGCPercent
	delta, step := 0.0, 0.0
	isWithinTolerance := false

	switch gcKind {
	case gcTriggerTime:
		// If gcforceperiod is triggered, reduce GOGC more aggressively.
		// During gcforceperiod, the gcThroughputRatio can be extremely low.
		// However, it should not be compared against the GC throughput goal,
		// since there is essentially no application work being done in this
		// phase. As a result, GC throughput is not a meaningful signal here.
		step = maxGOGCAdjustmentStep
		gcPercent = c.boundGCPercent(int32((1.0-step)*float64(currentGCPercent)), sample.metricsSample)
	case gcTriggerHeap:
		// If GC throughput exceeds the upper bound, decrease GOGC.
		gcThroughputRatioEMA := cpuStatusStats.gcThroughputRatioEMA.Load().(float64)
		if gcThroughputRatioEMA > c.upperBoundGoal {
			delta = gcThroughputRatioEMA - c.upperBoundGoal
			step = calculateAdjustmentStep(delta, gcThroughputDeltaBase)
			gcPercent = c.boundGCPercent(int32((1.0-step)*float64(currentGCPercent)), sample.metricsSample)
		} else if gcThroughputRatioEMA < c.lowerBoundGoal {
			delta = c.lowerBoundGoal - gcThroughputRatioEMA
			step = calculateAdjustmentStep(delta, gcThroughputDeltaBase)
			gcPercent = c.boundGCPercent(int32((1.0+step)*float64(currentGCPercent)), sample.metricsSample)
		} else {
			// do nothing case.
			isWithinTolerance = true
		}
	}

	if !isWithinTolerance {
		logger.Printf(
			"gc pacer: gc_kind=%s gc_throughput=%.3f%%->%.3f%% goal=%.3f%% gc_cpu_fraction=%.3f%% delta=%.3f%% step=%.3f%% gogc=%d->%d",
			gcKind,
			cpuStatusStats.gcThroughputRatio,
			cpuStatusStats.gcThroughputRatioEMA.Load().(float64),
			c.gcThroughputGoal,
			cpuStatusStats.gcCpuFractionShortTermEMA.Load().(float64),
			delta,
			step,
			currentGCPercent,
			gcPercent,
		)
	}

	if gcPercent != currentGCPercent {
		debug.SetGCPercent(int(gcPercent))
	}
}

// gcAdaptiveSwitch enables or disables the GC adaptive controller based on the debug settings.
func (c *gcAdaptiveControllerState) gcAdaptiveSwitch() {
	target := IsGCAdaptiveEnabled()
	// If the target state is the same as the current state, do nothing.
	if target == c.gcAdaptiveEnabled {
		return
	}

	var gogc int32
	if target {
		// If enabling GC adaptive control, set GOGC to the initial value, avoid GOGC is an invalid value.
		gogc = c.initialGCPercent
		if gogc < 0 {
			gogc = defaultGCPercent
		}
	} else {
		// If disabling GC adaptive control, reset GOGC to the initial value.
		gogc = c.initialGCPercent
	}

	debug.SetGCPercent(int(gogc))
	c.gcAdaptiveEnabled = target
}

// calculateAdjustmentStep calculates the adjustment step for GOGC based on the delta value and bound.
func calculateAdjustmentStep(delta float64, base float64) float64 {
	step := minGOGCAdjustmentStep + delta*(maxGOGCAdjustmentStep-minGOGCAdjustmentStep)/base
	return max(min(step, maxGOGCAdjustmentStep), minGOGCAdjustmentStep)
}

// detectGCEvent checks whether a GC event has occurred.
func detectGCEvent(preTimedMetricsSample timedMetricsSample) (timedMetricsSample, bool) {
	// Read metrics sample and make a preliminary check to see if there is a new GC cycle.
	newSample0 := newMetricsSample()
	if preTimedMetricsSample.gcCyclesTotal >= newSample0.gcCyclesTotal {
		// No new GC cycle, skip
		return timedMetricsSample{}, false
	}
	// New GC cycle detected, handle it.
	// GC may happen during the process of reading metrics, which may cause
	// the metrics sample are not from the same snapshot of one gc cycle.
	// To avoid this, we read the metrics again and compare with the previous read.
	newSample1 := newMetricsSample()
	// If they are different, it means GC may happen during the process,
	// we will skip this cycle and wait for the next tick to read metrics again.
	if newSample0.metricsSample != newSample1.metricsSample {
		return timedMetricsSample{}, false
	}
	return newSample1, true
}

func gcAdaptiveHandle(timer *time.Ticker) {
	var preTimedMetricsSample timedMetricsSample = newMetricsSample()
	for range timer.C {
		gcAdaptiveController.gcAdaptiveSwitch()
		if newSample, isGCEvent := detectGCEvent(preTimedMetricsSample); isGCEvent {
			switch gcKind := determineGCType(newSample, preTimedMetricsSample); gcKind {
			case gcTriggerHeap, gcTriggerTime:
				// Compute GC Throughput every gc cycle, but exclude gcTriggerCycle gc.
				cpuStatusStats.computeGCThroughput(newSample.metricsSample)
				// Handle heap-triggered GC cycle or periodic GC cycle, adjust GOGC based on GC throughput policy.
				gcAdaptiveController.adaptGCThroughputPolicy(newSample, gcKind)
			case gcTriggerCycle:
				// Forced GC cycle detected, skip adjustment for this cycle.
			}
			preTimedMetricsSample = newSample
		}
	}
}

// GC_ADAPTIVE_CONTROL_PERIOD_MS defines the period for updating GOGC.
func readGOGCCONTROLPERIODMSVALUE() time.Duration {
	p := os.Getenv("GC_ADAPTIVE_CONTROL_PERIOD_MS")
	if i, err := strconv.Atoi(p); err == nil && i > 0 {
		return time.Duration(i) * time.Millisecond
	}
	return adjustmentDefaultIntervalMs
}

func readGOGCUPPERLIMIT() int32 {
	p := os.Getenv("GOGC_UPPER_LIMIT")
	if n, err := strconv.Atoi(p); err == nil && n > 0 {
		return int32(n)
	}
	return -1
}

func readGOGCTHPRATIO() int32 {
	p := os.Getenv("GOGC_THPRATIO")
	if n, err := strconv.Atoi(p); err == nil && isValidThpRatio(int32(n)) {
		return int32(n)
	}
	return gcThroughputDefaultGoal
}

// GOGC_THPRATIO_ALPHA defines the lower bound ratio for adaptive GC throughput goal range.
// It is expressed as a percentage (0-100).
func readGOGCTHPRATIOALPHA() float64 {
	p := os.Getenv("GOGC_THPRATIO_ALPHA")
	if n, err := strconv.Atoi(p); err == nil && isValidThpRatio(int32(n)) {
		// Convert percentage to a decimal fraction.
		return float64(n) / 100.0
	}
	return gcThroughputDefaultGoalAlpha
}

func init() {
	// Read metrics sample to initialize GOGC and soft memory limit.
	metricsSample := newMetricsSample()
	gcAdaptiveController.init(
		formatGOGCValue(metricsSample.gogc),
		readGOGCUPPERLIMIT(),
		int64(metricsSample.memLimit),
		readGOGCTHPRATIO(),
		readGOGCTHPRATIOALPHA(),
	)
	adjustmentIntervalMs = readGOGCCONTROLPERIODMSVALUE()
	go gcAdaptiveHandle(time.NewTicker(adjustmentIntervalMs))
}
