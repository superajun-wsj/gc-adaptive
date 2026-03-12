package gcadaptive

import (
	"os"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestReadGOGCControlPeriodMsValue(t *testing.T) {
	Convey("readGOGCCONTROLPERIODMSVALUE returns default when env is invalid", t, func() {
		orig := os.Getenv("GC_ADAPTIVE_CONTROL_PERIOD_MS")
		defer func() { _ = os.Setenv("GC_ADAPTIVE_CONTROL_PERIOD_MS", orig) }()

		_ = os.Unsetenv("GC_ADAPTIVE_CONTROL_PERIOD_MS")
		So(readGOGCCONTROLPERIODMSVALUE(), ShouldEqual, adjustmentDefaultIntervalMs)

		_ = os.Setenv("GC_ADAPTIVE_CONTROL_PERIOD_MS", "0")
		So(readGOGCCONTROLPERIODMSVALUE(), ShouldEqual, adjustmentDefaultIntervalMs)

		_ = os.Setenv("GC_ADAPTIVE_CONTROL_PERIOD_MS", "not-a-number")
		So(readGOGCCONTROLPERIODMSVALUE(), ShouldEqual, adjustmentDefaultIntervalMs)
	})

	Convey("readGOGCCONTROLPERIODMSVALUE parses positive integer env", t, func() {
		orig := os.Getenv("GC_ADAPTIVE_CONTROL_PERIOD_MS")
		defer func() { _ = os.Setenv("GC_ADAPTIVE_CONTROL_PERIOD_MS", orig) }()

		_ = os.Setenv("GC_ADAPTIVE_CONTROL_PERIOD_MS", "123")
		So(readGOGCCONTROLPERIODMSVALUE(), ShouldEqual, 123*time.Millisecond)
	})
}

func TestReadGOGCUpperLimit(t *testing.T) {
	Convey("readGOGCUPPERLIMIT returns -1 when env is unset or invalid", t, func() {
		orig := os.Getenv("GOGC_UPPER_LIMIT")
		defer func() { _ = os.Setenv("GOGC_UPPER_LIMIT", orig) }()

		_ = os.Unsetenv("GOGC_UPPER_LIMIT")
		So(readGOGCUPPERLIMIT(), ShouldEqual, int32(-1))

		_ = os.Setenv("GOGC_UPPER_LIMIT", "0")
		So(readGOGCUPPERLIMIT(), ShouldEqual, int32(-1))

		_ = os.Setenv("GOGC_UPPER_LIMIT", "not-a-number")
		So(readGOGCUPPERLIMIT(), ShouldEqual, int32(-1))
	})

	Convey("readGOGCUPPERLIMIT parses positive integer env", t, func() {
		orig := os.Getenv("GOGC_UPPER_LIMIT")
		defer func() { _ = os.Setenv("GOGC_UPPER_LIMIT", orig) }()

		_ = os.Setenv("GOGC_UPPER_LIMIT", "200")
		So(readGOGCUPPERLIMIT(), ShouldEqual, int32(200))
	})
}

func TestReadGOGCThpRatio(t *testing.T) {
	Convey("readGOGCTHPRATIO returns default when env is unset or invalid", t, func() {
		orig := os.Getenv("GOGC_THPRATIO")
		defer func() { _ = os.Setenv("GOGC_THPRATIO", orig) }()

		_ = os.Unsetenv("GOGC_THPRATIO")
		So(readGOGCTHPRATIO(), ShouldEqual, int32(gcThroughputDefaultGoal))

		_ = os.Setenv("GOGC_THPRATIO", "0")
		So(readGOGCTHPRATIO(), ShouldEqual, int32(gcThroughputDefaultGoal))

		_ = os.Setenv("GOGC_THPRATIO", "200")
		So(readGOGCTHPRATIO(), ShouldEqual, int32(gcThroughputDefaultGoal))

		_ = os.Setenv("GOGC_THPRATIO", "not-a-number")
		So(readGOGCTHPRATIO(), ShouldEqual, int32(gcThroughputDefaultGoal))
	})

	Convey("readGOGCTHPRATIO parses valid percentage env", t, func() {
		orig := os.Getenv("GOGC_THPRATIO")
		defer func() { _ = os.Setenv("GOGC_THPRATIO", orig) }()

		_ = os.Setenv("GOGC_THPRATIO", "80")
		So(readGOGCTHPRATIO(), ShouldEqual, int32(80))
	})
}

func TestReadGOGCThpRatioAlpha(t *testing.T) {
	Convey("readGOGCTHPRATIOALPHA returns default when env is unset or invalid", t, func() {
		orig := os.Getenv("GOGC_THPRATIO_ALPHA")
		defer func() { _ = os.Setenv("GOGC_THPRATIO_ALPHA", orig) }()

		_ = os.Unsetenv("GOGC_THPRATIO_ALPHA")
		So(readGOGCTHPRATIOALPHA(), ShouldEqual, gcThroughputDefaultGoalAlpha)

		_ = os.Setenv("GOGC_THPRATIO_ALPHA", "0")
		So(readGOGCTHPRATIOALPHA(), ShouldEqual, gcThroughputDefaultGoalAlpha)

		_ = os.Setenv("GOGC_THPRATIO_ALPHA", "200")
		So(readGOGCTHPRATIOALPHA(), ShouldEqual, gcThroughputDefaultGoalAlpha)

		_ = os.Setenv("GOGC_THPRATIO_ALPHA", "not-a-number")
		So(readGOGCTHPRATIOALPHA(), ShouldEqual, gcThroughputDefaultGoalAlpha)
	})

	Convey("readGOGCTHPRATIOALPHA parses valid percentage env", t, func() {
		orig := os.Getenv("GOGC_THPRATIO_ALPHA")
		defer func() { _ = os.Setenv("GOGC_THPRATIO_ALPHA", orig) }()

		_ = os.Setenv("GOGC_THPRATIO_ALPHA", "80")
		So(readGOGCTHPRATIOALPHA(), ShouldEqual, 0.8)
	})
}
