package logger

// LogAttrs represents a key-value pair for log attributes.
type LogAttrs struct {
	Key   string // Key is the attribute key.
	Value string // Value is the attribute value.
}

// NewLogAttrs creates a new LogAttrs instance with the provided key and value.
//
// Parameters:
//   - key: The attribute key.
//   - value: The attribute value.
//
// Returns:
//
//	A new instance of LogAttrs with the specified key and value.
func NewLogAttrs(key, value string) LogAttrs {
	return LogAttrs{
		Key:   key,
		Value: value,
	}
}

// Logger is an interface for a structured logger with various log levels.
type Logger interface {
	// AppendAttrs appends additional attributes to the logger.
	//
	// Parameters:
	//   - attrs: A variadic list of LogAttrs to append.
	//
	// Returns:
	//   A new Logger instance with the appended attributes.
	AppendAttrs(attrs ...LogAttrs) Logger

	// Debug logs a debug message with the provided attributes.
	//
	// Parameters:
	//   - msg: The debug message to log.
	//   - attrs: A variadic list of LogAttrs to include with the message.
	Debug(msg string, attrs ...LogAttrs)

	// Info logs an informational message with the provided attributes.
	//
	// Parameters:
	//   - msg: The informational message to log.
	//   - attrs: A variadic list of LogAttrs to include with the message.
	Info(msg string, attrs ...LogAttrs)

	// Warning logs a warning message with the provided attributes.
	//
	// Parameters:
	//   - msg: The warning message to log.
	//   - attrs: A variadic list of LogAttrs to include with the message.
	Warning(msg string, attrs ...LogAttrs)

	// Error logs an error message with the provided attributes.
	//
	// Parameters:
	//   - msg: The error message to log.
	//   - error: The error to log.
	//   - attrs: A variadic list of LogAttrs to include with the message.
	Error(msg string, error error, attrs ...LogAttrs)

	// Fatal logs a fatal error message with the provided attributes and exits the program.
	//
	// Parameters:
	//   - msg: The fatal error message to log.
	//   - error: The error to log.
	//   - attrs: A variadic list of LogAttrs to include with the message.
	Fatal(msg string, error error, attrs ...LogAttrs)
}
