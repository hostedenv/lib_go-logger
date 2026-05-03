package logger

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func NewTestSlogLogger() *SlogLogger {
	return &SlogLogger{
		logger: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     new(slog.LevelVar),
			AddSource: true,
		})),
		attrs: []LogAttrs{},
	}
}

func getLogLevel(attrs []LogAttrs) string {
	var logLevel string
	for _, attr := range attrs {
		if attr.Key == "level" {
			logLevel = attr.Value
		}
	}
	return logLevel
}

func TestNewSlogLogger(t *testing.T) {
	logger := NewSlogLogger(LogLevelInfo)
	logLevel := getLogLevel(logger.attrs)

	assert.NotNil(t, logger)
	assert.Equal(t, LogLevelInfo, LogLevel(logLevel))
}

func TestNewSlogLoggerWithError(t *testing.T) {
	logger := NewSlogLogger(LogLevelError)
	logLevel := getLogLevel(logger.attrs)

	assert.NotNil(t, logger)
	assert.Equal(t, LogLevelError, LogLevel(logLevel))
}

func TestNewSlogLoggerWithWarn(t *testing.T) {
	logger := NewSlogLogger(LogLevelWarn)
	logLevel := getLogLevel(logger.attrs)

	assert.NotNil(t, logger)
	assert.Equal(t, LogLevelWarn, LogLevel(logLevel))
}

func TestNewSlogLoggerWithDebug(t *testing.T) {
	logger := NewSlogLogger(LogLevelDebug)
	logLevel := getLogLevel(logger.attrs)

	assert.NotNil(t, logger)
	assert.Equal(t, LogLevelDebug, LogLevel(logLevel))
}

func TestAppendAttrsAppendsAttributes(t *testing.T) {
	base := NewTestSlogLogger()
	attr1 := NewLogAttrs("key1", "value1")
	attr2 := NewLogAttrs("key2", "value2")

	child := base.AppendAttrs(attr1, attr2).(*SlogLogger)
	assert.Equal(t, 0, len(base.attrs))
	assert.Equal(t, 2, len(child.attrs))
	assert.Equal(t, attr1, child.attrs[0])
	assert.Equal(t, attr2, child.attrs[1])
}

func TestDebugLogsDebugMessage(t *testing.T) {
	logger := NewTestSlogLogger()
	logger.Debug("debug message", NewLogAttrs("key", "value"))
}

func TestInfoLogsInfoMessage(t *testing.T) {
	logger := NewTestSlogLogger()
	logger.Info("info message", NewLogAttrs("key", "value"))
}

func TestWarningLogsWarningMessage(t *testing.T) {
	logger := NewTestSlogLogger()
	logger.Warning("warning message", NewLogAttrs("key", "value"))
}

func TestErrorLogsErrorMessage(t *testing.T) {
	logger := NewTestSlogLogger()
	logger.Error("error message", assert.AnError, NewLogAttrs("key", "value"))
}

func TestFatalLogsFatalMessageAndExits(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		logger := NewTestSlogLogger()
		logger.Fatal("fatal message", assert.AnError, NewLogAttrs("key", "value"))
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=FatalLogsFatalMessageAndExits")
	cmd.Env = append(os.Environ(), "BE_CRASHER=1")
	err := cmd.Run()
	var e *exec.ExitError
	if errors.As(err, &e) && !e.Success() {
		return
	}
	t.Fatalf("process ran with err %v, want exit status 1", err)
}
