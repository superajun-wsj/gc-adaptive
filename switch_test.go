package gcadaptive

import (
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestParseEnv(t *testing.T) {
	orig := os.Getenv("GC_ADAPTIVE")
	defer func() {
		_ = os.Setenv("GC_ADAPTIVE", orig)
	}()

	Convey("parseEnv returns true for truthy GC_ADAPTIVE values", t, func() {
		for _, v := range []string{"1", "true", "TRUE", "on", "ON", "yes"} {
			_ = os.Setenv("GC_ADAPTIVE", v)
			flag := parseEnv()
			So(flag.Load(), ShouldBeTrue)
		}
	})

	Convey("parseEnv returns false when GC_ADAPTIVE is unset or non-truthy", t, func() {
		_ = os.Unsetenv("GC_ADAPTIVE")
		flag := parseEnv()
		So(flag.Load(), ShouldBeFalse)

		_ = os.Setenv("GC_ADAPTIVE", "0")
		flag = parseEnv()
		So(flag.Load(), ShouldBeFalse)
	})
}

func TestGCAdaptiveEnableDisable(t *testing.T) {
	Convey("EnableGCAdaptive and DisableGCAdaptive toggle global state", t, func() {
		// Backup and restore original state to avoid cross-test interference.
		orig := gcAdaptiveEnabled.Load()
		defer gcAdaptiveEnabled.Store(orig)

		gcAdaptiveEnabled.Store(false)
		So(IsGCAdaptiveEnabled(), ShouldBeFalse)

		EnableGCAdaptive()
		So(IsGCAdaptiveEnabled(), ShouldBeTrue)

		DisableGCAdaptive()
		So(IsGCAdaptiveEnabled(), ShouldBeFalse)
	})
}
