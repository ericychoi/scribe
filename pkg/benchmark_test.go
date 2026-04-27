package scribe

import (
	"io"
	"testing"
)

type SmallEvent struct {
	UserID string `json:"user_id"`
	Action string `json:"action"`
	Status int    `json:"status"`
}

type MediumEvent struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Action    string `json:"action"`
	Status    int    `json:"status"`
	Timestamp int64  `json:"timestamp"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	SessionID string `json:"session_id"`
	RequestID string `json:"request_id"`
	Duration  int    `json:"duration"`
}

type LargeEvent struct {
	F1  string `json:"f1"`
	F2  string `json:"f2"`
	F3  string `json:"f3"`
	F4  string `json:"f4"`
	F5  string `json:"f5"`
	F6  string `json:"f6"`
	F7  string `json:"f7"`
	F8  string `json:"f8"`
	F9  string `json:"f9"`
	F10 string `json:"f10"`
	F11 string `json:"f11"`
	F12 string `json:"f12"`
	F13 string `json:"f13"`
	F14 string `json:"f14"`
	F15 string `json:"f15"`
	F16 string `json:"f16"`
	F17 string `json:"f17"`
	F18 string `json:"f18"`
	F19 string `json:"f19"`
	F20 string `json:"f20"`
	F21 string `json:"f21"`
	F22 string `json:"f22"`
	F23 string `json:"f23"`
	F24 string `json:"f24"`
	F25 string `json:"f25"`
	F26 string `json:"f26"`
	F27 string `json:"f27"`
	F28 string `json:"f28"`
	F29 string `json:"f29"`
	F30 string `json:"f30"`
	F31 string `json:"f31"`
	F32 string `json:"f32"`
	F33 string `json:"f33"`
	F34 string `json:"f34"`
	F35 string `json:"f35"`
	F36 string `json:"f36"`
	F37 string `json:"f37"`
	F38 string `json:"f38"`
	F39 string `json:"f39"`
	F40 string `json:"f40"`
	F41 int    `json:"f41"`
	F42 int    `json:"f42"`
	F43 int    `json:"f43"`
	F44 int    `json:"f44"`
	F45 int    `json:"f45"`
	F46 int    `json:"f46"`
	F47 int    `json:"f47"`
	F48 int    `json:"f48"`
	F49 int    `json:"f49"`
	F50 int    `json:"f50"`
	F51 bool   `json:"f51"`
	F52 bool   `json:"f52"`
	F53 bool   `json:"f53"`
	F54 bool   `json:"f54"`
	F55 bool   `json:"f55"`
	F56 int64  `json:"f56"`
	F57 int64  `json:"f57"`
	F58 int64  `json:"f58"`
	F59 int64  `json:"f59"`
	F60 int64  `json:"f60"`
	F61 string `json:"f61"`
	F62 string `json:"f62"`
	F63 string `json:"f63"`
	F64 string `json:"f64"`
	F65 string `json:"f65"`
	F66 string `json:"f66"`
	F67 string `json:"f67"`
	F68 string `json:"f68"`
	F69 string `json:"f69"`
	F70 string `json:"f70"`
	F71 string `json:"f71"`
	F72 string `json:"f72"`
	F73 string `json:"f73"`
	F74 string `json:"f74"`
	F75 string `json:"f75"`
	F76 string `json:"f76"`
	F77 string `json:"f77"`
	F78 string `json:"f78"`
	F79 string `json:"f79"`
	F80 string `json:"f80"`
	F81 int    `json:"f81"`
	F82 int    `json:"f82"`
	F83 int    `json:"f83"`
	F84 int    `json:"f84"`
	F85 int    `json:"f85"`
	F86 int    `json:"f86"`
	F87 int    `json:"f87"`
	F88 int    `json:"f88"`
	F89 int    `json:"f89"`
	F90 int    `json:"f90"`
	F91 bool   `json:"f91"`
	F92 bool   `json:"f92"`
	F93 bool   `json:"f93"`
	F94 bool   `json:"f94"`
	F95 bool   `json:"f95"`
	F96 int64  `json:"f96"`
	F97 int64  `json:"f97"`
	F98 int64  `json:"f98"`
	F99 int64  `json:"f99"`
	F100 int64 `json:"f100"`
}

func BenchmarkSmallStruct(b *testing.B) {
	p := New(false, io.Discard, io.Discard, nil, nil, func(int) {})
	event := SmallEvent{
		UserID: "user123",
		Action: "login",
		Status: 200,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Print(event)
	}
}

func BenchmarkMediumStruct(b *testing.B) {
	p := New(false, io.Discard, io.Discard, nil, nil, func(int) {})
	event := MediumEvent{
		UserID:    "user123",
		Email:     "test@example.com",
		Action:    "login",
		Status:    200,
		Timestamp: 1234567890,
		IP:        "192.168.1.1",
		UserAgent: "Mozilla/5.0",
		SessionID: "sess123",
		RequestID: "req123",
		Duration:  150,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Print(event)
	}
}

func BenchmarkLargeStruct(b *testing.B) {
	p := New(false, io.Discard, io.Discard, nil, nil, func(int) {})
	event := LargeEvent{
		F1: "value1", F2: "value2", F3: "value3", F4: "value4", F5: "value5",
		F6: "value6", F7: "value7", F8: "value8", F9: "value9", F10: "value10",
		F41: 1, F42: 2, F43: 3, F44: 4, F45: 5,
		F51: true, F52: false, F53: true, F54: false, F55: true,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Print(event)
	}
}

func BenchmarkWithContext(b *testing.B) {
	staticCtx := []byte(`,"app":"benchtest"`)
	dynamicCtx := func() []byte { return []byte(`,"ts":1234567890`) }
	p := New(false, io.Discard, io.Discard, staticCtx, dynamicCtx, func(int) {})
	event := MediumEvent{
		UserID: "user123",
		Action: "login",
		Status: 200,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Print(event)
	}
}

func BenchmarkMap(b *testing.B) {
	p := New(false, io.Discard, io.Discard, nil, nil, func(int) {})
	event := map[string]any{
		"user_id": "user123",
		"action":  "login",
		"status":  200,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Print(event)
	}
}
