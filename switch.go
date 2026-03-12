// Copyright 2026 ByteDance
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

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
