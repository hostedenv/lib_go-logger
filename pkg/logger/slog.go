package logger

import (
	"log/slog"
	"os"
	"runtime"
	"strconv"
)

type LogLevel string

const (
	LogLevelError LogLevel = "error"
	LogLevelWarn  LogLevel = "warn"
	LogLevelInfo  LogLevel = "info"
	LogLevelDebug LogLevel = "debug"
)

type SlogLogger struct {
	logger *slog.Logger
	attrs  []LogAttrs
}

func NewSlogLogger(logLevel LogLevel, attrs ...LogAttrs) *SlogLogger {
	lvl := new(slog.LevelVar)
	switch logLevel {
	case LogLevelError:
		lvl.Set(slog.LevelError)
	case LogLevelWarn:
		lvl.Set(slog.LevelWarn)
	case LogLevelDebug:
		lvl.Set(slog.LevelDebug)
	case LogLevelInfo:
		lvl.Set(slog.LevelInfo)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))

	attrs = append(attrs, LogAttrs{"level", string(logLevel)})
	return &SlogLogger{logger: logger, attrs: attrs}
}

func (s *SlogLogger) adaptAttrs(attrs ...LogAttrs) []any {
	total := len(s.attrs) + len(attrs)
	values := make([]any, total)
	i := 0
	for _, attr := range s.attrs {
		values[i] = slog.Any(attr.Key, attr.Value)
		i++
	}
	for _, attr := range attrs {
		values[i] = slog.Any(attr.Key, attr.Value)
		i++
	}
	return values
}

func (s *SlogLogger) AppendAttrs(attrs ...LogAttrs) Logger {
	if len(attrs) == 0 {
		return s
	}
	n := len(s.attrs) + len(attrs)
	merged := make([]LogAttrs, n)
	copy(merged, s.attrs)
	copy(merged[len(s.attrs):], attrs)
	return &SlogLogger{
		logger: s.logger,
		attrs:  merged,
	}
}

func (s *SlogLogger) log(level func(string, ...any), msg string, attrs ...LogAttrs) {
	level(msg, s.adaptAttrs(attrs...)...)
}

func (s *SlogLogger) logWithCaller(level func(string, ...any), msg string, attrs ...LogAttrs) {
	pc, file, line, ok := runtime.Caller(2)
	if ok {
		attrs = append(attrs, LogAttrs{"func", runtime.FuncForPC(pc).Name()})
		attrs = append(attrs, LogAttrs{"file", file})
		attrs = append(attrs, LogAttrs{"line", strconv.Itoa(line)})
	}
	s.log(level, msg, attrs...)
}

func (s *SlogLogger) Debug(msg string, attrs ...LogAttrs) {
	s.logWithCaller(s.logger.Debug, msg, attrs...)
}

func (s *SlogLogger) Info(msg string, attrs ...LogAttrs) {
	s.logWithCaller(s.logger.Info, msg, attrs...)
}

func (s *SlogLogger) Warning(msg string, attrs ...LogAttrs) {
	s.logWithCaller(s.logger.Warn, msg, attrs...)
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (s *SlogLogger) Error(msg string, err error, attrs ...LogAttrs) {
	s.logWithCaller(s.logger.Error, msg, append(attrs, LogAttrs{"error", errorText(err)})...)
}

func (s *SlogLogger) Fatal(msg string, err error, attrs ...LogAttrs) {
	s.logWithCaller(s.logger.Error, msg, append(attrs, LogAttrs{"error", errorText(err)})...)
	os.Exit(1)
}
