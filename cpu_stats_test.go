package gcadaptive

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestEmaSmoothing(t *testing.T) {
	Convey("emaSmoothing blends high and light values", t, func() {
		// gcThroughputEMAAlpha is 0.4, so the lighter value should have smaller weight.
		result := emaSmoothing(80, 20)
		So(result, ShouldBeGreaterThan, 20.0)
		So(result, ShouldBeLessThan, 80.0)
	})
}

func TestComputeGCThroughputHelper(t *testing.T) {
	Convey("computeGCThroughput handles basic percentages", t, func() {
		So(computeGCThroughput(50, 100), ShouldEqual, 50.0)
		So(computeGCThroughput(0, 100), ShouldEqual, 0.0)
		So(computeGCThroughput(200, 100), ShouldEqual, 100.0)
	})
}

func TestCpuStatsComputeGCThroughput(t *testing.T) {
	Convey("cpuStatsGC.computeGCThroughput updates ratios after initialization", t, func() {
		var stats cpuStatsGC
		stats.gcThroughputRatioEMA.Store(float64(0))
		stats.gcCpuFractionShortTermEMA.Store(float64(0))

		// First sample initializes accumulated times, but does not yet compute ratios.
		s1 := metricsSample{
			cpuUser:       10,
			cpuTotal:      20,
			cpuGCMarkIdle: 1,
			cpuGCTotal:    5,
			cpuScavenge:   2,
		}
		stats.computeGCThroughput(s1)
		So(stats.accumTimeInitialized, ShouldBeTrue)
		So(stats.gcThroughputRatio, ShouldEqual, 0.0)

		// Second sample allows us to compute deltas and update ratios.
		s2 := metricsSample{
			cpuUser:       20,
			cpuTotal:      40,
			cpuGCMarkIdle: 2,
			cpuGCTotal:    10,
			cpuScavenge:   4,
		}
		stats.computeGCThroughput(s2)

		So(stats.gcThroughputRatio, ShouldBeGreaterThan, 0.0)
		So(stats.gcThroughputRatioEMA.Load().(float64), ShouldBeGreaterThan, 0.0)
		So(stats.gcCpuFractionShortTermEMA.Load().(float64), ShouldBeGreaterThan, 0.0)
	})
}
