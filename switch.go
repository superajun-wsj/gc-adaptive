package gcadaptive

import (
	"os"
	"sync/atomic"
)

var gcAdaptiveEnabled *atomic.Bool = parseEnv()

func parseEnv() *atomic.Bool {
	var flag = atomic.Bool{}
	switch os.Getenv("GC_ADAPTIVE") {
	case "1", "true", "TRUE", "on", "ON", "yes":
		flag.Store(true)
		return &flag
	}
	return &flag
}

// EnableGCAdaptive turns on GC adaptive control, allowing the library to adjust
// GC parameters based on runtime metrics.
func EnableGCAdaptive() {
	gcAdaptiveEnabled.Store(true)
}

// DisableGCAdaptive turns off GC adaptive control, preventing the library from
// making any adjustments to GC parameters.
func DisableGCAdaptive() {
	gcAdaptiveEnabled.Store(false)
}

// isGCAdaptiveEnabled returns true if GC adaptive control is enabled, false otherwise.
func IsGCAdaptiveEnabled() bool {
	return gcAdaptiveEnabled.Load()
}
