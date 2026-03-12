package gcadaptive

import (
	"math"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFormatGOGCValue(t *testing.T) {
	Convey("formatGOGCValue converts MaxUint64 to -1", t, func() {
		So(formatGOGCValue(math.MaxUint64), ShouldEqual, int32(-1))
	})

	Convey("formatGOGCValue passes through normal values", t, func() {
		So(formatGOGCValue(0), ShouldEqual, int32(0))
		So(formatGOGCValue(100), ShouldEqual, int32(100))
	})
}
