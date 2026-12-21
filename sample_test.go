package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDelta(t *testing.T) {
	a := raw{100, 40, nil, map[identity]counter{{1, 1}: {"same", 20}, {2, 2}: {"old", 25}}}
	b := raw{300, 90, nil, map[identity]counter{{1, 1}: {"same", 40}, {2, 3}: {"new", 100}}}
	s := delta(a, b)
	if *s.CPU != 75 || len(s.Top) != 1 || s.Top[0].CPU != 10 {
		t.Fatal(s)
	}
}
func TestMissing(t *testing.T) {
	a := raw{total: 100, idle: 50}
	for _, b := range []raw{{}, a, {total: 150, idle: 120}, {total: 110, idle: 20}} {
		s := delta(a, b)
		if s.CPU != nil || s.RAM != nil {
			t.Fatal(s)
		}
	}
	if percent(2, 0) != nil || percent(12, 10) != nil || delta(raw{}, a).CPU != nil {
		t.Fatal("invalid counters")
	}
}
func TestExport(t *testing.T) {
	m := monitor{}
	m.Live.Top = []process{{"C:\\Users\\alice\\game.exe --secret my-host /home/alice", 872, 5}}
	m.Runs.B = &run{nil, 10, []point{{1, percent(1, 2), nil}}, []float64{.75}}
	handler := m.serve("localhost", "key")
	w := httptest.NewRecorder()
	handler(w, httptest.NewRequest("GET", "http://localhost/key/?op=export", nil))
	var r report
	if json.Unmarshal(w.Body.Bytes(), &r) != nil || r.B.Markers[0] != .75 || *r.B.Samples[0].CPU != 50 {
		t.Fatal(w.Body)
	}
	for _, s := range []string{"alice", "my-host", "secret", "872", "Name", "PID", "home", "Users", "exe", "Top"} {
		if strings.Contains(w.Body.String(), s) {
			t.Fatal(s)
		}
	}
	for _, u := range []string{"http://localhost/wrong/", "http://foreign/key/", "http://localhost/key/?op=A"} {
		w = httptest.NewRecorder()
		handler(w, httptest.NewRequest("GET", u, nil))
		if w.Code < 400 {
			t.Fatal(u)
		}
	}
}
func BenchmarkSample(b *testing.B) {
	prev := read()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		next := read()
		delta(prev, next)
		prev = next
	}
}
func TestGroupingAndPrivateChanges(t *testing.T) {
	a := raw{total: 100, procs: map[identity]counter{}}
	b := raw{total: 200, procs: map[identity]counter{}}
	for i := uint64(1); i <= 8; i++ {
		id := identity{i, i}
		a.procs[id] = counter{"sensitive.exe", 1}
		b.procs[id] = counter{"sensitive.exe", i + 1}
	}
	s := delta(a, b)
	if len(s.Top) != 6 || s.groups["sensitive.exe"] != 36 {
		t.Fatal(s)
	}
	first, second := &run{}, &run{}
	first.observe(map[string]float64{"stable": 3})
	second.observe(s.groups)
	second.observe(map[string]float64{"stable": 4})
	c := changes(first, second)
	if len(c) != 2 || c[0].A.N != 0 || c[0].B.N != 1 || rank(c[0]) != 36 || rank(c[1]) != 1 {
		t.Fatal(c)
	}
	m := monitor{}
	m.Runs = report{first, second}
	m.Changes = c
	for _, op := range []string{"state", "export"} {
		w := httptest.NewRecorder()
		m.serve("localhost", "key")(w, httptest.NewRequest("GET", "http://localhost/key/?op="+op, nil))
		if strings.Contains(w.Body.String(), "sensitive.exe") != (op == "state") {
			t.Fatal(w.Body)
		}
	}
}
