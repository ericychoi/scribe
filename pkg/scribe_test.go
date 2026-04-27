package scribe

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	var buf bytes.Buffer
	var debugBuf bytes.Buffer
	staticCtx := []byte(`,"app":"test"`)
	dynamicCtx := func() []byte { return []byte(`,"ts":123`) }
	exitFunc := func(code int) {}

	p := New(true, &buf, &debugBuf, staticCtx, dynamicCtx, exitFunc)
	require.NotNil(t, p)

	printer, ok := p.(*printer)
	require.True(t, ok)
	assert.True(t, printer.isDebug.Load())
	assert.Equal(t, staticCtx, printer.staticContext)
}

func TestPrint(t *testing.T) {
	var buf bytes.Buffer
	staticCtx := []byte(`,"app":"test"`)
	dynamicCtx := func() []byte { return []byte(`,"ts":123`) }
	exitFunc := func(code int) {}

	p := New(false, &buf, &buf, staticCtx, dynamicCtx, exitFunc)

	p.Print(map[string]any{"foo": "bar"})

	output := strings.TrimSpace(buf.String())
	expected := `{
		"foo": "bar",
		"event": "_anonymous_",
		"ts": 123,
		"app": "test"
	}`

	assert.JSONEq(t, expected, output)
}

func TestPrintWithEvent(t *testing.T) {
	var buf bytes.Buffer
	p := New(false, &buf, &buf, nil, nil, func(int) {})

	p.Print(map[string]any{"event": "custom_event", "data": 42})

	output := buf.String()
	assert.Contains(t, output, `"event":"custom_event"`)
	assert.Contains(t, output, `"data":42`)
	assert.Equal(t, 1, strings.Count(output, `"event"`))
}

func TestPrintStruct(t *testing.T) {
	var buf bytes.Buffer
	p := New(false, &buf, &buf, nil, nil, func(int) {})

	type EventTestEvent struct {
		Message string
		Count   int
	}

	p.Print(EventTestEvent{Message: "hello", Count: 5})

	t.Logf("Output: %s", buf.String())

	output := buf.String()
	assert.Contains(t, output, `"Message":"hello"`)
	assert.Contains(t, output, `"Count":5`)
	assert.Contains(t, output, `"event":"test_event"`)
}

func TestAssertNoErr(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		var buf bytes.Buffer
		exitCalled := false
		exitFunc := func(code int) {
			exitCalled = true
		}
		p := New(false, &buf, &buf, nil, nil, exitFunc)

		p.AssertNoErr(nil)

		assert.Empty(t, buf.String())
		assert.False(t, exitCalled)
	})

	t.Run("non-nil error", func(t *testing.T) {
		var buf bytes.Buffer
		exitCode := -1
		exitFunc := func(code int) {
			exitCode = code
		}
		p := New(false, &buf, &buf, nil, nil, exitFunc)

		p.AssertNoErr(assert.AnError)

		output := strings.TrimSpace(buf.String())
		expected := `{
			"event": "error",
			"reason": "assert.AnError general error for testing",
			"error": "assertion failed"
		}`

		assert.JSONEq(t, expected, output)
		assert.Equal(t, 2, exitCode)
	})
}

func TestDebugf(t *testing.T) {
	t.Run("debug enabled", func(t *testing.T) {
		var buf bytes.Buffer
		var debugBuf bytes.Buffer
		p := New(true, &buf, &debugBuf, nil, nil, func(int) {})

		p.Debugf("test message: %s %d", "foo", 42)
		t.Logf("Debug output: %s", debugBuf.String())

		output := debugBuf.String()
		assert.Contains(t, output, "test message: foo 42")
		assert.Contains(t, output, "Z ") // Timestamp prefix in RFC3339Nano format
		assert.Empty(t, buf.String())
	})

	t.Run("debug disabled", func(t *testing.T) {
		var buf bytes.Buffer
		var debugBuf bytes.Buffer
		p := New(false, &buf, &debugBuf, nil, nil, func(int) {})

		p.Debugf("test message: %s %d", "foo", 42)
		t.Logf("Debug output: %s", debugBuf.String())

		assert.Empty(t, debugBuf.String())
		assert.Empty(t, buf.String())
	})
}

func TestNewDefaultPrinter(t *testing.T) {
	p := NewDefaultPrinter("myapp")
	require.NotNil(t, p)

	printer, ok := p.(*printer)
	require.True(t, ok)
	assert.False(t, printer.isDebug.Load())
	assert.Contains(t, string(printer.staticContext), `"app":"myapp"`)
}

func TestDefaultPrinterWithJSONTags(t *testing.T) {
	var buf bytes.Buffer
	staticCtx := []byte(`,"app":"testapp"`)
	dynamicCtx := func() []byte {
		return []byte(`,"time":"2024-01-15T10:30:00Z"`)
	}
	p := New(false, &buf, &buf, staticCtx, dynamicCtx, func(int) {})

	type UserLoginEvent struct {
		UserID   string `json:"user_id"`
		Email    string `json:"email"`
		Success  bool   `json:"success"`
		Attempts int    `json:"attempts,omitempty"`
	}

	event := UserLoginEvent{
		UserID:  "user123",
		Email:   "test@example.com",
		Success: true,
	}

	p.Print(event)

	output := strings.TrimSpace(buf.String())
	expected := `{
		"user_id": "user123",
		"email": "test@example.com",
		"success": true,
		"event": "user_login_event",
		"time": "2024-01-15T10:30:00Z",
		"app": "testapp"
	}`

	t.Logf("Output: %s", output)

	assert.JSONEq(t, expected, output)
}

func TestDefaultPrinterWithEventJSONTag(t *testing.T) {
	var buf bytes.Buffer
	staticCtx := []byte(`,"app":"testapp"`)
	p := New(false, &buf, &buf, staticCtx, nil, func(int) {})

	type CustomEvent struct {
		Event   string `json:"event"`
		Message string `json:"message"`
	}

	event := CustomEvent{
		Event:   "custom_action",
		Message: "something happened",
	}

	p.Print(event)

	output := strings.TrimSpace(buf.String())
	expected := `{
		"event": "custom_action",
		"message": "something happened",
		"app": "testapp"
	}`

	assert.JSONEq(t, expected, output)
}

func TestSetDebug(t *testing.T) {
	var buf bytes.Buffer
	p := New(false, &buf, &buf, nil, nil, func(int) {})

	printer, ok := p.(*printer)
	require.True(t, ok)
	assert.False(t, printer.isDebug.Load())

	SetDebug(p, true)
	assert.True(t, printer.isDebug.Load())

	SetDebug(p, false)
	assert.False(t, printer.isDebug.Load())
}

func TestPrintEmptyObject(t *testing.T) {
	var buf bytes.Buffer
	p := New(false, &buf, &buf, nil, nil, func(int) {})

	p.Print(map[string]any{})

	output := buf.String()
	assert.Contains(t, output, `"event":"_anonymous_"`)
	assert.Contains(t, output, `{`)
	assert.Contains(t, output, `}`)
}

func TestPrintConcurrent(t *testing.T) {
	var mu sync.Mutex
	var lines []string

	// Capture output line by line in a thread-safe way
	captureWriter := &safeWriter{
		write: func(p []byte) (n int, err error) {
			mu.Lock()
			defer mu.Unlock()
			line := string(bytes.TrimSpace(p))
			if line != "" {
				lines = append(lines, line)
			}
			return len(p), nil
		},
	}

	p := New(false, captureWriter, captureWriter, nil, nil, func(int) {})

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			p.Print(map[string]any{"index": n})
		}(i)
	}

	wg.Wait()

	assert.Equal(t, 10, len(lines))
}

type safeWriter struct {
	write func([]byte) (int, error)
}

func (w *safeWriter) Write(p []byte) (n int, err error) {
	return w.write(p)
}
