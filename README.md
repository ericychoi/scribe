# scribe

Fast, zero-allocation structured JSON logger for Go for event-based logging.

## Features

- **Zero allocations** for struct logging via buffer pooling
- **Auto-generated event names** from struct types (`UserLoginEvent` → `"user_login_event"`)
- **Context injection** - app name, timestamps, custom fields added automatically
- **JSON tag support** - logs structs exactly as they serialize
- **Thread-safe** with atomic operations and pooled buffers

## Installation

```bash
go get github.com/ericychoi/scribe
```

## Usage

### Basic Logging

```go
logger := scribe.NewDefaultPrinter("myapp")

type UserLogin struct {
    UserID string `json:"user_id"`
    Email  string `json:"email"`
}

logger.Print(UserLogin{
    UserID: "user123",
    Email:  "user@example.com",
})
// Output: {"user_id":"user123","email":"user@example.com","event":"user_login","time":"2024-01-15T10:30:00Z","app":"myapp"}
```

### Error Logging

No special plumbing needed - just make your error JSON-able:

```go
type DatabaseError struct {
    Query    string `json:"query"`
    Duration int    `json:"duration_ms"`
    Err      string `json:"error"`
}

func (e DatabaseError) Error() string {
    return e.Err
}

// Log the error directly
err := DatabaseError{
    Query:    "SELECT * FROM users",
    Duration: 150,
    Err:      "connection timeout",
}
logger.Print(err)
// Output: {"query":"SELECT * FROM users","duration_ms":150,"error":"connection timeout","event":"database_error","time":"...","app":"myapp"}
```

### Custom Event Names

```go
type Metrics struct {
    CPU float64 `json:"cpu"`
    Mem float64 `json:"mem"`
}

func (Metrics) EventName() string {
    return "system_metrics"
}

logger.Print(Metrics{CPU: 45.2, Mem: 78.5})
// Output: {"cpu":45.2,"mem":78.5,"event":"system_metrics",...}
```

### Debug Output

```go
scribe.SetDebug(logger, true)
logger.Debugf("processing user %s", userID)
// Output: 2024-01-15T10:30:00.123456Z processing user user123
```

### Custom Context

```go
import "bytes"

var buf bytes.Buffer
staticCtx := []byte(`,"service":"api"`)
dynamicCtx := func() []byte {
    return []byte(fmt.Sprintf(`,"request_id":"%s"`, getRequestID()))
}

printer := scribe.New(false, &buf, &buf, staticCtx, dynamicCtx, os.Exit)
```

## Performance

Benchmarks on Apple M3 Pro:

```
BenchmarkSmallStruct    13055007    91.69 ns/op    0 B/op    0 allocs/op
BenchmarkMediumStruct    7390587   162.4  ns/op    0 B/op    0 allocs/op
BenchmarkLargeStruct     1857942   645.9  ns/op    0 B/op    0 allocs/op
```

Struct logging has zero allocations. Maps allocate due to reflection overhead.

## Design

- **Buffer pooling** (`sync.Pool`) eliminates allocations
- **Reflection caching** - event names and field lookups cached per type
- **Direct byte manipulation** - appends context without re-marshaling
- **go-json** encoder for fast serialization

## License

MIT

## TODO
* use sync.Map
