package scribe

import (
	"bytes"

	json "github.com/goccy/go-json"
)

func (p *printer) Marshal(v any, buf *bytes.Buffer) error {
	e := json.NewEncoder(buf)
	e.SetEscapeHTML(false)
	e.SetIndent("", "")
	err := e.Encode(v)
	if err != nil {
		return err
	}

	// chop off the last curly brace so we can append stuff inside the object
	b := buf.Bytes()
	b = bytes.TrimSpace(b)
	b = b[:len(b)-1]

	// if we have an empty object, we don't want to append comma
	isEmpty := false
	if len(b) == 1 {
		isEmpty = true
	}
	hasEvent := hasEventKey(v)
	if !hasEvent {
		if !isEmpty {
			b = append(b, ',')
		}
		b = append(b, `"event":"`...)
		b = append(b, getEventName(v)...)
		b = append(b, '"')
	}

	if p.dynamicContext != nil {
		b = append(b, p.dynamicContext()...)
	}
	if len(p.staticContext) > 0 {
		b = append(b, p.staticContext...)
	}
	b = append(b, '}')
	buf.Reset()
	buf.Write(b)
	buf.WriteByte('\n')

	return nil
}
