# Example HTTP Server

Minimal HTTP server demonstrating scribe logging.

## Run

```bash
go run main.go
```

## Test

```bash
# Valid request
curl -X POST http://localhost:8080/api/test -d '{"user":"test"}'

# Invalid JSON
curl -X POST http://localhost:8080/api/test -d 'invalid'
```

## Output

Valid request logs:
```json
{"method":"POST","path":"/api/test","ip":"[::1]:54321","event":"request","time":"2024-01-15T10:30:00Z","app":"example"}
```

Invalid JSON logs:
```json
{"code":400,"reason":"invalid json","event":"http_error","time":"2024-01-15T10:30:00Z","app":"example"}
```
