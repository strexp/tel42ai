// Package logger provides minimal structured logging for the IVR system.
package logger

import (
	"log"
)

var verbose = false

// SetVerbose enables or disables verbose logging.
func SetVerbose(v bool) {
	verbose = v
}

// Error logs an error message.
func Error(format string, v ...interface{}) {
	log.Printf("[ERROR] "+format, v...)
}

// Info logs an informational message.
func Info(format string, v ...interface{}) {
	log.Printf("[INFO] "+format, v...)
}

// Debug logs a debug message only when verbose mode is enabled.
func Debug(format string, v ...interface{}) {
	if verbose {
		log.Printf("[DEBUG] "+format, v...)
	}
}
