package gcadaptive

import (
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestReadSIGMOIDKVALUE(t *testing.T) {
	Convey("readSIGMOIDKVALUE returns default when env is unset or invalid", t, func() {
		orig := os.Getenv("GC_ADAPTIVE_SIGMOID_K")
		defer func() {
			_ = os.Setenv("GC_ADAPTIVE_SIGMOID_K", orig)
		}()

		_ = os.Unsetenv("GC_ADAPTIVE_SIGMOID_K")
		So(readSIGMOIDKVALUE(), ShouldEqual, sigmoidKDefaultValue)

		_ = os.Setenv("GC_ADAPTIVE_SIGMOID_K", "0")
		So(readSIGMOIDKVALUE(), ShouldEqual, sigmoidKDefaultValue)

		_ = os.Setenv("GC_ADAPTIVE_SIGMOID_K", "not-a-number")
		So(readSIGMOIDKVALUE(), ShouldEqual, sigmoidKDefaultValue)
	})

	Convey("readSIGMOIDKVALUE parses positive integer from env", t, func() {
		orig := os.Getenv("GC_ADAPTIVE_SIGMOID_K")
		defer func() {
			_ = os.Setenv("GC_ADAPTIVE_SIGMOID_K", orig)
		}()

		_ = os.Setenv("GC_ADAPTIVE_SIGMOID_K", "5")
		So(readSIGMOIDKVALUE(), ShouldEqual, 5.0)
	})
}

func TestSigmoidLinearMappingAndComputeGoal(t *testing.T) {
	Convey("sigmoidLinearMapping is monotonic around zero", t, func() {
		minVal := 0.5
		maxVal := 0.95
		k := 3.0

		low := sigmoidLinearMapping(-1.0, k, maxVal, minVal)
		mid := sigmoidLinearMapping(0.0, k, maxVal, minVal)
		high := sigmoidLinearMapping(1.0, k, maxVal, minVal)

		So(low, ShouldBeLessThan, mid)
		So(mid, ShouldBeLessThan, high)
		So(high, ShouldBeLessThanOrEqualTo, maxVal)
	})

	Convey("computeGCThroughputGoal returns a reasonable percentage", t, func() {
		origK := sigmoidKValue
		defer func() { sigmoidKValue = origK }()
		sigmoidKValue = 2.0

		upper := 95.0
		lower := 70.0
		_ = lower // keep for documentation of intended range
		goal := computeGCThroughputGoal(0.5, upper, lower)

		So(goal, ShouldBeGreaterThan, 0.0)
		So(goal, ShouldBeLessThanOrEqualTo, upper)
	})
}
