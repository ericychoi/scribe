package scribe

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHasEventKey(t *testing.T) {
	t.Run("map with event key", func(t *testing.T) {
		assert.True(t, hasEventKey(map[string]any{"event": "test"}))
	})

	t.Run("map with Event key", func(t *testing.T) {
		assert.True(t, hasEventKey(map[string]any{"Event": "test"}))
	})

	t.Run("map without event key", func(t *testing.T) {
		assert.False(t, hasEventKey(map[string]any{"foo": "bar"}))
	})

	t.Run("struct with Event field", func(t *testing.T) {
		type EventStruct struct {
			Event string
		}
		assert.True(t, hasEventKey(EventStruct{}))
	})

	t.Run("struct with event json tag", func(t *testing.T) {
		type TaggedStruct struct {
			MyEvent string `json:"event"`
		}
		assert.True(t, hasEventKey(TaggedStruct{}))
	})

	t.Run("struct without event", func(t *testing.T) {
		type NoEventStruct struct {
			Data string
		}
		assert.False(t, hasEventKey(NoEventStruct{}))
	})
}

func TestGetEventName(t *testing.T) {
	t.Run("EventName method", func(t *testing.T) {
		e := testEventWithMethod{}
		assert.Equal(t, "custom_name", getEventName(e))
	})

	t.Run("struct name conversion", func(t *testing.T) {
		type UserLoginEvent struct{}
		assert.Equal(t, "user_login_event", getEventName(UserLoginEvent{}))
	})

	t.Run("caching", func(t *testing.T) {
		type CachedEvent struct{}
		name1 := getEventName(CachedEvent{})
		name2 := getEventName(CachedEvent{})
		assert.Equal(t, name1, name2)
	})
}

func TestMakeEventName(t *testing.T) {
	t.Run("strips Event prefix", func(t *testing.T) {
		type EventUserLogin struct{}
		assert.Equal(t, "user_login", makeEventName(EventUserLogin{}))
	})

	t.Run("strips event prefix lowercase", func(t *testing.T) {
		type eventUserLogin struct{}
		assert.Equal(t, "user_login", makeEventName(eventUserLogin{}))
	})

	t.Run("anonymous struct", func(t *testing.T) {
		assert.Equal(t, "_anonymous_", makeEventName(struct{}{}))
	})

	t.Run("CamelCase conversion", func(t *testing.T) {
		type PDFLoader struct{}
		assert.Equal(t, "pdf_loader", makeEventName(PDFLoader{}))
	})
}

type testEventWithMethod struct{}

func (testEventWithMethod) EventName() string {
	return "custom_name"
}
