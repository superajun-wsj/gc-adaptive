package gcadaptive

import (
	"math"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestIsValidThpRatio(t *testing.T) {
	Convey("isValidThpRatio accepts values in (0,100]", t, func() {
		So(isValidThpRatio[int32](1), ShouldBeTrue)
		So(isValidThpRatio[int32](100), ShouldBeTrue)
		So(isValidThpRatio[int32](0), ShouldBeFalse)
		So(isValidThpRatio[int32](101), ShouldBeFalse)

		So(isValidThpRatio[float64](1.0), ShouldBeTrue)
		So(isValidThpRatio[float64](100.0), ShouldBeTrue)
		So(isValidThpRatio[float64](0.0), ShouldBeFalse)
		So(isValidThpRatio[float64](101.0), ShouldBeFalse)
	})
}

func TestIsValidThpRatioRange(t *testing.T) {
	Convey("isValidThpRatioRange validates upper/lower range", t, func() {
		So(isValidThpRatioRange(80, 60), ShouldBeTrue)
		So(isValidThpRatioRange(60, 80), ShouldBeFalse)
		So(isValidThpRatioRange(0, 10), ShouldBeFalse)
		So(isValidThpRatioRange(110, 10), ShouldBeFalse)
	})
}

func TestDetermineGCType(t *testing.T) {
	Convey("determineGCType returns gcTriggerCycle when cycles are forced", t, func() {
		pre := timedMetricsSample{metricsSample: metricsSample{gcCyclesTotal: 10, gcCyclesForced: 1}, time: time.Now()}
		cur := timedMetricsSample{metricsSample: metricsSample{gcCyclesTotal: 12, gcCyclesForced: 3}, time: pre.time.Add(time.Second)}
		So(determineGCType(cur, pre), ShouldEqual, gcTriggerCycle)
	})

	Convey("determineGCType returns gcTriggerTime when periodic GC fires", t, func() {
		pre := timedMetricsSample{metricsSample: metricsSample{gcCyclesTotal: 10, gcCyclesForced: 1}, time: time.Now()}
		cur := timedMetricsSample{metricsSample: metricsSample{gcCyclesTotal: 11, gcCyclesForced: 1}, time: pre.time.Add(periodicGCIntervalThreshold)}
		So(determineGCType(cur, pre), ShouldEqual, gcTriggerTime)
	})

	Convey("determineGCType returns gcTriggerHeap by default", t, func() {
		pre := timedMetricsSample{metricsSample: metricsSample{gcCyclesTotal: 10, gcCyclesForced: 1}, time: time.Now()}
		cur := timedMetricsSample{metricsSample: metricsSample{gcCyclesTotal: 11, gcCyclesForced: 1}, time: pre.time.Add(time.Second)}
		So(determineGCType(cur, pre), ShouldEqual, gcTriggerHeap)
	})
}

func TestCalculateAdjustmentStep(t *testing.T) {
	Convey("calculateAdjustmentStep clamps between min and max", t, func() {
		step := calculateAdjustmentStep(0, gcThroughputDeltaBase)
		So(step, ShouldEqual, minGOGCAdjustmentStep)

		step = calculateAdjustmentStep(gcThroughputDeltaBase, gcThroughputDeltaBase)
		So(step, ShouldEqual, maxGOGCAdjustmentStep)

		step = calculateAdjustmentStep(gcThroughputDeltaBase*2, gcThroughputDeltaBase)
		So(step, ShouldEqual, maxGOGCAdjustmentStep)
	})
}

func TestEstimateMaxGOGC(t *testing.T) {
	Convey("estimateMaxGOGC respects mem limit and lower/upper bounds", t, func() {
		c := &gcAdaptiveControllerState{
			gcGOGCUpperLimit: 200,
			gcGOGCLowerLimit: 30,
		}

		sample := metricsSample{memLimit: 1024, heapLive: 512}
		So(c.estimateMaxGOGC(sample), ShouldEqual, int32(100))

		sample = metricsSample{memLimit: 512, heapLive: 1024}
		So(c.estimateMaxGOGC(sample), ShouldEqual, c.gcGOGCLowerLimit)

		sample = metricsSample{memLimit: math.MaxInt64, heapLive: 512}
		So(c.estimateMaxGOGC(sample), ShouldEqual, c.gcGOGCUpperLimit)
	})
}

func TestBoundGCPercent(t *testing.T) {
	Convey("boundGCPercent clamps gcPercent into [lower, estimatedUpper]", t, func() {
		c := &gcAdaptiveControllerState{
			gcGOGCUpperLimit: 200,
			gcGOGCLowerLimit: 30,
		}
		sample := metricsSample{memLimit: 1024, heapLive: 512}

		So(c.boundGCPercent(500, sample), ShouldEqual, int32(100))
		So(c.boundGCPercent(10, sample), ShouldEqual, c.gcGOGCLowerLimit)
	})
}
