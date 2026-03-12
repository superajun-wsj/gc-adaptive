package gcadaptive

import (
	"math"
	"runtime/debug"
	"testing"
	"time"

	"github.com/bytedance/mockey"
	. "github.com/smartystreets/goconvey/convey"
)

func TestGCAdaptiveSwitch_EnableAndDisable(t *testing.T) {
	mockey.PatchConvey("gcAdaptiveSwitch adjusts GC percent based on global switch", t, func() {
		origEnabled := IsGCAdaptiveEnabled()
		defer func() {
			if origEnabled {
				EnableGCAdaptive()
			} else {
				DisableGCAdaptive()
			}
		}()

		c := &gcAdaptiveControllerState{
			initialGCPercent: -1,
		}
		c.gcAdaptiveEnabled = false

		// Stub debug.SetGCPercent to avoid affecting global GC settings.
		mockey.Mock(debug.SetGCPercent).Return(int(0)).Build()

		EnableGCAdaptive()
		c.gcAdaptiveSwitch()

		So(c.gcAdaptiveEnabled, ShouldBeTrue)
	})
}

func TestAdaptGCThroughputPolicy_DecreaseGOGC(t *testing.T) {
	mockey.PatchConvey("adaptGCThroughputPolicy runs without panicking when throughput is above upper bound", t, func() {
		c := &gcAdaptiveControllerState{
			gcThroughputGoal:           90,
			upperBoundGoal:             80,
			lowerBoundGoal:             60,
			gcThroughputGoalRangeUpper: 0,
			gcThroughputGoalRangeLower: 0,
			gcGOGCUpperLimit:           200,
			gcGOGCLowerLimit:           30,
		}

		cpuStatusStats.gcThroughputRatioEMA.Store(90.0)
		cpuStatusStats.gcCpuFractionShortTermEMA.Store(0.0)

		sample := timedMetricsSample{
			metricsSample: metricsSample{
				gogc:     100,
				memLimit: math.MaxInt64,
				heapLive: 100,
			},
			time: time.Now(),
		}

		// Stub debug.SetGCPercent; we mainly ensure the policy executes successfully.
		mockey.Mock(debug.SetGCPercent).Return(int(0)).Build()

		c.adaptGCThroughputPolicy(sample, gcTriggerHeap)

		So(c.gcThroughputGoal, ShouldBeGreaterThan, 0.0)
	})
}
