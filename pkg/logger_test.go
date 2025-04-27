package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockLogger struct {
	attrs []LogAttrs
}

func (m *MockLogger) AppendAttrs(attrs ...LogAttrs) Logger {
	m.attrs = append(m.attrs, attrs...)
	return m
}

func (m *MockLogger) Debug(msg string, attrs ...LogAttrs)            {}
func (m *MockLogger) Info(msg string, attrs ...LogAttrs)             {}
func (m *MockLogger) Warning(msg string, attrs ...LogAttrs)          {}
func (m *MockLogger) Error(msg string, err error, attrs ...LogAttrs) {}
func (m *MockLogger) Fatal(msg string, err error, attrs ...LogAttrs) {}

func TestNewLogAttrs(t *testing.T) {
	attr := NewLogAttrs("key", "value")
	assert.Equal(t, "key", attr.Key)
	assert.Equal(t, "value", attr.Value)
}

func TestAppendAttrs(t *testing.T) {
	logger := &MockLogger{}
	attr1 := LogAttrs{Key: "key1", Value: "value1"}
	attr2 := LogAttrs{Key: "key2", Value: "value2"}

	logger.AppendAttrs(attr1, attr2)
	assert.Equal(t, 2, len(logger.attrs))
	assert.Equal(t, attr1, logger.attrs[0])
	assert.Equal(t, attr2, logger.attrs[1])
}

func TestDebug(t *testing.T) {
	logger := &MockLogger{}
	logger.Debug("debug message", LogAttrs{Key: "key", Value: "value"})
}

func TestInfo(t *testing.T) {
	logger := &MockLogger{}
	logger.Info("info message", LogAttrs{Key: "key", Value: "value"})
}

func TestWarning(t *testing.T) {
	logger := &MockLogger{}
	logger.Warning("warning message", LogAttrs{Key: "key", Value: "value"})
}

func TestError(t *testing.T) {
	logger := &MockLogger{}
	logger.Error("error message", assert.AnError, LogAttrs{Key: "key", Value: "value"})
}

func TestFatal(t *testing.T) {
	logger := &MockLogger{}
	logger.Fatal("fatal message", assert.AnError, LogAttrs{Key: "key", Value: "value"})
}
