package gcadaptive

import (
	"io"
	"log"
	"os"
)

var logger = log.New(io.Discard, "[gc-adaptive] ", log.LstdFlags)

func init() {
	// Enable debug logging if GC_ADAPTIVE_DEBUG environment variable is set.
	switch os.Getenv("GC_ADAPTIVE_DEBUG") {
	case "1", "true", "TRUE", "on", "ON", "yes":
		logger.SetOutput(log.Writer())
	}
}

// SetLogger sets the logger to use for logging. If l is nil, the logger will be set to discard.
func SetLogger(l *log.Logger) {
	if l != nil {
		logger = l
	} else {
		logger.SetOutput(io.Discard)
	}
}

// EnableDebug enables debug logging by setting the logger output to stderr.
func EnableDebug() {
	logger.SetOutput(log.Writer())
}
