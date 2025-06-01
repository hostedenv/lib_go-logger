# Development Guidelines for lib_go-logger

This document provides guidelines for developing and maintaining the `lib_go-logger` project.

## Build/Configuration Instructions

### Prerequisites

- Go 1.24.0 or later
- Git

### Setup

1. Clone the repository:
   ```sh
   git clone https://github.com/hostedenv/lib_go-logger.git
   cd lib_go-logger
   ```

2. Install dependencies:
   ```sh
   go mod download
   ```

3. Build the project:
   ```sh
   go build ./...
   ```

## Testing Information

### Running Tests

To run all tests:

```sh
go test ./...
```

To run tests with verbose output:

```sh
go test -v ./...
```

To run a specific test file:

```sh
go test -v ./pkg/logger/slog_test.go
```

To run a specific test function:

```sh
go test -v -run TestNewSlogLogger ./pkg/logger
```

### Test Coverage

To generate test coverage:

```sh
go test -cover ./...
```

For a detailed coverage report:

```sh
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Adding New Tests

1. Create a test file with the naming convention `*_test.go` in the same package as the code being tested.

2. Import the necessary testing packages:
   ```go
   import (
       "testing"
       "github.com/stretchr/testify/assert"
   )
   ```

3. Write test functions with the naming convention `Test*`:
   ```go
   func TestMyFunction(t *testing.T) {
       // Test setup
       // Call the function being tested
       // Assert the results
       assert.Equal(t, expected, actual)
   }
   ```

4. For testing log output, capture stdout:
   ```go
   oldStdout := os.Stdout
   r, w, _ := os.Pipe()
   os.Stdout = w
   
   // Call logging functions
   
   w.Close()
   os.Stdout = oldStdout
   
   var buf bytes.Buffer
   io.Copy(&buf, r)
   output := buf.String()
   
   // Assert on the output
   ```

5. For testing fatal functions that call `os.Exit()`, use a subprocess approach as shown in `TestFatalLogsFatalMessageAndExits` in `slog_test.go`.

### Example Test

Here's a simple test example:

```go
package main

import (
    "bytes"
    "encoding/json"
    "io"
    "os"
    "strings"
    "testing"
    
    "github.com/hostedenv/lib_go-logger/pkg/logger"
    "github.com/stretchr/testify/assert"
)

func TestLoggerExample(t *testing.T) {
    // Capture stdout to verify log output
    oldStdout := os.Stdout
    r, w, _ := os.Pipe()
    os.Stdout = w
    
    // Create a new logger with debug level
    log := logger.NewSlogLogger(logger.LogLevelDebug)
    
    // Log a message with an attribute
    log.AppendAttrs(logger.NewLogAttrs("component", "test_example")).
        Info("Test message")
    
    // Restore stdout
    w.Close()
    os.Stdout = oldStdout
    
    // Read captured output
    var buf bytes.Buffer
    io.Copy(&buf, r)
    output := buf.String()
    
    // Verify output contains expected data
    assert.Contains(t, output, "INFO")
    assert.Contains(t, output, "Test message")
    assert.Contains(t, output, "component")
    assert.Contains(t, output, "test_example")
    
    // Parse JSON to verify structure
    var logData map[string]interface{}
    err := json.Unmarshal([]byte(strings.TrimSpace(output)), &logData)
    assert.NoError(t, err, "Output should be valid JSON")
    assert.Equal(t, "Test message", logData["msg"])
    assert.Equal(t, "test_example", logData["component"])
}
```

## Additional Development Information

### Code Style

- Follow standard Go code style and conventions as outlined in [Effective Go](https://golang.org/doc/effective_go) and [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).
- Use `gofmt` or `goimports` to format code.
- Add comprehensive comments for exported functions, types, and constants.

### Project Structure

- `pkg/logger/logger.go`: Contains the Logger interface and LogAttrs type definitions.
- `pkg/logger/slog.go`: Contains the SlogLogger implementation that wraps the standard library's slog package.
- Test files are co-located with the code they test.

### Logging Levels

The library supports the following log levels:
- `LogLevelDebug`: For detailed debugging information
- `LogLevelInfo`: For general information
- `LogLevelWarn`: For warning messages
- `LogLevelError`: For error messages

### Working with Attributes

Attributes are key-value pairs that can be added to log messages:

1. Create attributes using `NewLogAttrs`:
   ```go
   attr := logger.NewLogAttrs("key", "value")
   ```

2. Add attributes to a logger:
   ```go
   log = log.AppendAttrs(attr)
   ```

3. Or add attributes directly when logging:
   ```go
   log.Info("message", logger.NewLogAttrs("key", "value"))
   ```

### Error Handling

When logging errors, use the Error or Fatal methods:

```go
err := someFunction()
if err != nil {
    log.Error("Failed to execute function", err)
    // or for fatal errors
    log.Fatal("Critical failure", err)
}
```

### Performance Considerations

- The logger uses JSON formatting which has some performance overhead.
- For high-throughput applications, consider setting the log level appropriately to reduce unnecessary logging.
- Avoid creating new loggers frequently; reuse logger instances when possible.