package gcadaptive

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGCStateCheckGCStabilityByCyclesAndTime(t *testing.T) {
	Convey("checkGCStability becomes true when cycle or time thresholds are met", t, func() {
		state := &gcState{startupTimestamp: time.Now().Add(-gcStableTimeThreshold - time.Second)}
		sample := timedMetricsSample{
			metricsSample: metricsSample{gcCyclesTotal: gcStableCycleThreshold + 1},
			time:          time.Now(),
		}
		So(state.checkGCStability(sample), ShouldBeTrue)
	})
}

func TestGCStateHeapAliveStdDevAndValidCount(t *testing.T) {
	Convey("heapAliveStdDevRatioSquared and heapAliveCacheValidCount behave as expected", t, func() {
		state := &gcState{}
		for i := 0; i < gcHeapAliveCacheSize; i++ {
			state.heapAliveCache[i] = 100
		}
		So(state.heapAliveCacheValidCount(), ShouldEqual, int32(gcHeapAliveCacheSize))
		So(state.heapAliveStdDevRatioSquared(), ShouldEqual, 0.0)
	})
}
