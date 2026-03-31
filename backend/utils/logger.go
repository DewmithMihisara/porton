// Package utils provides shared utility functions used across the application.
package utils

import (
	"fmt"
	"os"
	"time"
)

// logLevel represents the severity of a log message.
type logLevel string

const (
	levelInfo  logLevel = "INFO"
	levelWarn  logLevel = "WARN"
	levelError logLevel = "ERROR"
)

// log writes a formatted log line to stdout (or stderr for errors).
// Format: [2006-01-02 15:04:05] LEVEL  message
func log(level logLevel, msg string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] %-5s %s\n", timestamp, level, msg)
	if level == levelError {
		fmt.Fprint(os.Stderr, line)
	} else {
		fmt.Fprint(os.Stdout, line)
	}
}

// Info logs an informational message (e.g. app started, port assigned).
func Info(msg string) {
	log(levelInfo, msg)
}

// Warn logs a warning message (e.g. port already in use, retry needed).
func Warn(msg string) {
	log(levelWarn, msg)
}

// Error logs an error message to stderr (e.g. failed to start process).
func Error(msg string) {
	log(levelError, msg)
}

// Infof logs a formatted informational message.
func Infof(format string, args ...any) {
	Info(fmt.Sprintf(format, args...))
}

// Warnf logs a formatted warning message.
func Warnf(format string, args ...any) {
	Warn(fmt.Sprintf(format, args...))
}

// Errorf logs a formatted error message.
func Errorf(format string, args ...any) {
	Error(fmt.Sprintf(format, args...))
}
