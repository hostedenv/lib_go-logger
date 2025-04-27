# logs

`gohost/logs` is a structured logging package for Go that wraps around the `slog` package. It provides various log levels and allows for the inclusion of custom attributes in log messages.

## Installation

To install the package, use the following command:

```sh
go get github.com/localenv-io/backend/packages
```
## Usage

```go

package main

import "github.com/hostedenv/gohost/logs"

// Create a new logger
logger := logs.NewLogger(logs.LogLevelDebug)

logger.Debug("This is a debug message")
logger.Info("This is an info message")
logger.Warning("This is a warning message")
logger.Error("This is an error message")

// This will log the message and exit the program
logger.Fatal("This is a fatal message")
```

## Custom Attributes

You can add custom attributes to log messages using the `AppendAttrs` method. The attributes will be included in all subsequent log messages.

```go
package main

import "github.com/hostedenv/gohost/logs"

// Create a new logger
logger := logs.NewLogger(logs.LogLevelDebug)


logger = logger.AppendAttrs(logs.LogAttrs{Key: "user", Value: "john_doe"})
logger.Info("This is an info message")
```
