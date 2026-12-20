# lib_go-logger

MIT licensed. Catalog: https://hostedenv.com/docs/libraries.
`Error` and `Fatal` accept a nil error.

`github.com/hostedenv/lib_go-logger/pkg/logger` is a structured logging package for Go that wraps around the `slog` package. It provides various log levels and allows for the inclusion of custom attributes in log messages.

## Installation

To install the package, use the following command:

```sh
go get github.com/hostedenv/lib_go-logger
```

## Usage

```go
package main

import (
    "errors"
    "github.com/hostedenv/lib_go-logger/pkg/logger"
)

// Create a new logger
log := logger.NewSlogLogger(logger.LogLevelDebug)

log.Debug("This is a debug message")
log.Info("This is an info message")
log.Warning("This is a warning message")
log.Error("This is an error message", errors.New("sample error"))

// This will log the message and exit the program
log.Fatal("This is a fatal message", errors.New("fatal error"))
```

## Custom Attributes

You can add custom attributes to log messages using the `AppendAttrs` method. The attributes will be included in all subsequent log messages.

```go
package main

import (
    "github.com/hostedenv/lib_go-logger/pkg/logger"
)

// Create a new logger
log := logger.NewSlogLogger(logger.LogLevelDebug)

// Add custom attributes
log = log.AppendAttrs(logger.LogAttrs{Key: "user", Value: "john_doe"})
log.Info("This is an info message")

// You can also create attributes using the helper function
log = log.AppendAttrs(logger.NewLogAttrs("requestID", "abc123"))
log.Info("This is another info message")
```

## Logging Levels

The library supports the following log levels:
- `LogLevelDebug`: For detailed debugging information
- `LogLevelInfo`: For general information
- `LogLevelWarn`: For warning messages
- `LogLevelError`: For error messages

## Error Handling

When logging errors, use the Error or Fatal methods:

```go
err := someFunction()
if err != nil {
    log.Error("Failed to execute function", err)
    // or for fatal errors
    log.Fatal("Critical failure", err)
}
```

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

## Project Structure

- `pkg/logger/logger.go`: Contains the Logger interface and LogAttrs type definitions.
- `pkg/logger/slog.go`: Contains the SlogLogger implementation that wraps the standard library's slog package.
- Test files are co-located with the code they test.

## Performance Considerations

- The logger uses JSON formatting which has some performance overhead.
- For high-throughput applications, consider setting the log level appropriately to reduce unnecessary logging.
- Avoid creating new loggers frequently; reuse logger instances when possible.

## Code Style

- Follow standard Go code style and conventions as outlined in [Effective Go](https://golang.org/doc/effective_go) and [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).
- Use `gofmt` or `goimports` to format code.
- Add comprehensive comments for exported functions, types, and constants.

## License

MIT. See [LICENSE](LICENSE).
