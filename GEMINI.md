# Project: Pulse

## Project Overview

Pulse is a command-line interface (CLI) tool written in Go that traces network requests and provides a detailed breakdown of timing for various phases, including DNS lookup, TCP connection, TLS handshake, server processing, and content transfer. It is designed to give developers insights into network performance, similar to the network analysis tools found in web browsers like Chrome DevTools.

The tool is built using the `cobra` library for its command structure and `lipgloss` for styled terminal output. The core logic resides in the `pkg/trace` package, which uses `net/http/httptrace` to capture detailed metrics about the HTTP request lifecycle.

## Building and Running

### Prerequisites

- Go 1.25 or higher

### Building from source

To build the project, you can use the standard `go build` command:

```sh
go build -o pulse .
```

### Running the application

Once built, you can run the application by providing a URL as an argument:

```sh
./pulse https://example.com
```

### Running tests

To run the tests for this project, use the `go test` command:

```sh
go test ./...
```

## Development Conventions

- **Structure**: The project follows a standard Go project layout, with the main application entry point in `main.go`, command definitions in the `cmd/` directory, and reusable logic in the `pkg/` directory.
- **Dependencies**: Dependencies are managed using Go Modules, with `go.mod` and `go.sum` files tracking the required packages.
- **Commands**: The CLI is built with `cobra`, with the root command defined in `cmd/root.go`.
- **Styling**: Terminal output styling is handled by the `lipgloss` library.
- **Tracing**: The core network tracing functionality is implemented in `pkg/trace/tracer.go` using Go's built-in `httptrace` capabilities.
