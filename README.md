# lib_go-logger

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
