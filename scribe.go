package scribe

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type Printer interface {
	Print(any)
	AssertNoErr(error)
	Debugf(string, ...any)
}

var bufPool = sync.Pool{
	New: func() any {
		return bytes.NewBuffer(nil)
	},
}

type printer struct {
	writer      io.Writer
	debugWriter io.Writer
	isDebug     atomic.Bool

	// staticContext is inserted verbatim at the end of the JSON object on every
	// Event(), e.g. { "foo":1 $context }
	staticContext []byte

	// dynamicContext is a function that returns a part of JSON object to be inserted
	dynamicContext func() []byte

	// exitFunc is used to exit the program in AssertNoErr. It is set to os.Exit by default, but can be overridden in tests.
	exitFunc func(int)
}

func New(d bool, w, dw io.Writer, staticContext []byte, dynamicContext func() []byte, ef func(int)) Printer {
	p := &printer{
		writer:         w,
		debugWriter:    dw,
		staticContext:  staticContext,
		dynamicContext: dynamicContext,
		exitFunc:       ef,
	}
	p.isDebug.Store(d)
	return p
}

func (p *printer) Print(v any) {
	buf := bufPool.Get().(*bytes.Buffer)
	defer bufPool.Put(buf)
	err := p.Marshal(v, buf)
	if err != nil {
		p.Debugf("scribe.Print.Marshal:fatal error: %s, value: %+v", err, v)
	}
	_, err = p.writer.Write(buf.Bytes())
	if err != nil {
		p.Debugf("scribe.Print.Write:fatal error: %s, value: %+v", err, v)
	}
	buf.Reset()
}

func (p *printer) AssertNoErr(err error) {
	if err == nil {
		return
	}
	p.Print(map[string]any{
		"event":  "error",
		"reason": err.Error(),
		"error":  "assertion failed",
	})
	p.exitFunc(2)
}

func (p *printer) Debugf(format string, args ...any) {
	if !p.isDebug.Load() {
		return
	}
	buf := bufPool.Get().(*bytes.Buffer)
	defer bufPool.Put(buf)
	buf.WriteString(time.Now().UTC().Format(time.RFC3339Nano))
	buf.WriteString(" ")
	fmt.Fprintf(buf, format+"\n", args...)
	io.Copy(p.debugWriter, buf)
	buf.Reset()
}

func NewDefaultPrinter(appName string) Printer {
	staticContext := []byte(`,"app":"` + appName + `"`)
	dynamicContext := func() []byte {
		// timestamp, in RFC3339Nano format, e.g. "2024-06-17T15:04:05.999999999Z"
		buf := bufPool.Get().(*bytes.Buffer)
		defer bufPool.Put(buf)
		buf.Reset()
		buf.WriteString(`,"time":"`)
		buf.WriteString(time.Now().UTC().Format(time.RFC3339Nano))
		buf.WriteString(`"`)
		result := append([]byte(nil), buf.Bytes()...)
		buf.Reset()
		return result
	}
	return New(false, os.Stdout, os.Stdout, staticContext, dynamicContext, os.Exit)
}

// SetDebug enables or disables the debug output of Printer. If debug is
// disabled, then calls to Debugf will disappear.
func SetDebug(p Printer, d bool) {
	pp, ok := p.(*printer)
	if !ok {
		return
	}
	pp.isDebug.Store(d)
}
