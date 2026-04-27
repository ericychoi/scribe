# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**scribe** is a Go library for structured JSON logging with minimal overhead. The library focuses on performance through buffer pooling, reflection caching, and atomic operations.

## Architecture

### Core Components

- **`scribe.go`**: Main printer implementation
  - `Printer` interface defines the public API (`Print`, `AssertNoErr`, `Debugf`)
  - `printer` struct manages output writers, debug state, and context injection
  - Buffer pooling via `sync.Pool` minimizes allocations
  - Static and dynamic context allow injecting metadata (app name, timestamp) into every log event

- **`json.go`**: Custom JSON marshaling
  - Wraps `github.com/goccy/go-json` for performance
  - Automatically injects `"event"` field if missing
  - Appends static context (e.g., `"app":"myapp"`) and dynamic context (e.g., timestamp) to every JSON object
  - Modifies JSON bytes directly to avoid re-marshaling

- **`event.go`**: Event naming and introspection
  - `hasEventKey()` checks if struct/map has an "event" field (cached per type)
  - `getEventName()` auto-generates event names from struct type names (e.g., `EventFooBar` → `"foo_bar"`)
  - Supports `EventName() string` method for custom event names
  - Caching via `sync.RWMutex` and `map[reflect.Type]` reduces reflection overhead

- **`camelcase.go`**: CamelCase splitting utility
  - Used by `makeEventName()` to convert `MyClass` → `["My", "Class"]`
  - Handles edge cases: digits, unicode, acronyms (e.g., `PDFLoader` → `["PDF", "Loader"]`)

## Commands

### Testing
```bash
go test .                  # Run all tests
go test -v .               # Verbose test output
go test -race .            # Run with race detector
go test -bench=. -benchmem # Run benchmarks
```

### Building
```bash
go build .                 # Build package
go mod vendor              # Vendor dependencies
go mod tidy                # Clean dependencies
```

### Linting
```bash
gofmt -l -w .              # Format code
go vet .                   # Static analysis
goimports -w .             # Organize imports
```

## Development Notes

### Concurrency Safety
- `printer.isDebug` uses `atomic.Bool` for lock-free reads/writes
- Event caches use `sync.RWMutex` with read-heavy patterns (RLock for reads, Lock for writes)
- Buffer pool (`sync.Pool`) allows concurrent access without explicit locking

### Performance Patterns
- Buffer reuse via `sync.Pool` avoids allocations in hot paths
- Reflection caching (event names, event keys) computed once per type
- Direct byte manipulation in `Marshal()` instead of re-marshaling full objects

### Event Naming Convention
1. If struct implements `EventName() string`, use that
2. Otherwise, auto-generate from type name:
   - Strip `Event` prefix if present
   - Split by CamelCase: `FooBar` → `["Foo", "Bar"]`
   - Join with underscores and lowercase: `"foo_bar"`
   - Anonymous structs → `"_anonymous_"`

## Dependencies

- `github.com/goccy/go-json`: Fast JSON encoder/decoder (see **MD-3** in global config for rationale)
