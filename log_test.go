package gcadaptive

import (
	"io"
	"log"
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSetLoggerWithNonNil(t *testing.T) {
	Convey("SetLogger replaces global logger when non-nil", t, func() {
		orig := logger
		defer func() { logger = orig }()

		var buf io.Writer = io.Discard
		l := log.New(buf, "[test] ", 0)
		SetLogger(l)
		So(logger, ShouldEqual, l)
	})
}

func TestSetLoggerWithNil(t *testing.T) {
	Convey("SetLogger(nil) sets output to discard", t, func() {
		orig := logger
		defer func() { logger = orig }()

		logger = log.New(os.Stderr, "[gc-adaptive] ", log.LstdFlags)
		SetLogger(nil)
		So(logger.Writer(), ShouldEqual, io.Discard)
	})
}

func TestEnableDebug(t *testing.T) {
	Convey("EnableDebug redirects logger output to standard logger", t, func() {
		orig := logger
		defer func() { logger = orig }()

		logger = log.New(io.Discard, "[gc-adaptive] ", log.LstdFlags)
		EnableDebug()
		So(logger.Writer(), ShouldEqual, log.Writer())
	})
}

func isDebugEnvEnabled() bool {
	switch os.Getenv("GC_ADAPTIVE_DEBUG") {
	case "1", "true", "TRUE", "on", "ON", "yes":
		return true
	}
	return false
}

func TestLoggerInitEnvControl(t *testing.T) {
	Convey("logger init honors GC_ADAPTIVE_DEBUG env", t, func() {
		if isDebugEnvEnabled() {
			So(logger.Writer(), ShouldEqual, log.Writer())
		} else {
			So(logger.Writer(), ShouldEqual, io.Discard)
		}
	})
}
