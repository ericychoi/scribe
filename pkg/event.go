package scribe

import (
	"reflect"
	"strings"
	"sync"
)

// TODO: replace with sync.Map
var (
	eventKeyCache      = map[reflect.Type]bool{}
	eventKeyCacheLock  sync.RWMutex
	eventNameCache     = map[reflect.Type]string{}
	eventNameCacheLock sync.RWMutex
)

// hasEventKey checks if the given struct or map has an "event" key, which is required for scribe events.
// It also caches the result for struct types to avoid expensive reflection on every event.
func hasEventKey(v any) (success bool) {
	kind := reflect.TypeOf(v).Kind()
	if kind == reflect.Map {
		for _, k := range reflect.ValueOf(v).MapKeys() {
			key := k.String()
			if key == "event" || key == "Event" {
				success = true
				break
			}
		}
	} else if kind == reflect.Struct {
		var ok bool

		structType := reflect.Indirect(reflect.ValueOf(v)).Type()

		eventKeyCacheLock.RLock()
		success, ok = eventKeyCache[structType]
		eventKeyCacheLock.RUnlock()

		if ok {
			return
		}

		for i := 0; i < structType.NumField(); i++ {
			field := structType.Field(i)
			if field.Name == "Event" {
				success = true
				break
			}

			jsonTagVal, _ := field.Tag.Lookup("json")
			if jsonTagVal != "" && strings.Split(jsonTagVal, ",")[0] == "event" {
				success = true
				break
			}
		}

		eventKeyCacheLock.Lock()
		eventKeyCache[structType] = success
		eventKeyCacheLock.Unlock()
	}

	return
}

// getEventName returns an event name based on a given struct (using a cached
// value if available).
func getEventName(v any) string {
	if e, ok := v.(interface {
		EventName() string
	}); ok {
		return e.EventName()
	}

	t := reflect.TypeOf(v)

	eventNameCacheLock.RLock()
	n, ok := eventNameCache[t]
	eventNameCacheLock.RUnlock()

	if ok {
		return n
	}

	n = makeEventName(v)
	eventNameCacheLock.Lock()
	eventNameCache[t] = n
	eventNameCacheLock.Unlock()

	return n
}

// makeEventName constructs an event name based on a given struct. If the struct
// is anonymous, then it will return `_anonymous_`
func makeEventName(v any) string {
	name := reflect.TypeOf(v).Name()
	if name == "" {
		return "_anonymous_"
	}
	if len(name) >= 5 {
		if prefix := name[:5]; prefix == "event" || prefix == "Event" {
			name = name[5:]
		}
	}
	nameParts := SplitByCamelCase(name)
	return strings.ToLower(strings.Join(nameParts, "_"))
}
