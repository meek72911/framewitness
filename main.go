package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

type run struct {
	local    map[string]observed
	Duration int
	Samples  []point
	Markers  []float64
}
type report struct{ A, B *run }
type state struct {
	Changes []change
	Live    snapshot
	OS      string
	Runs    report
	Active  string
	Elapsed float64
	History []point
}
type monitor struct {
	sync.Mutex
	state
	prev  raw
	start time.Time
	draft *run
	timer *time.Ticker
}

func (m *monitor) begin(slot string, d int) {
	m.prev = read()
	m.start = time.Now()
	m.timer.Reset(time.Second)
	m.Active = slot
	m.draft = &run{nil, d, []point{}, []float64{}}
}
func (m *monitor) tick() {
	m.Lock()
	defer m.Unlock()
	if m.draft != nil && time.Since(m.start) < time.Second*9/10 {
		return
	}
	next := read()
	m.Live = delta(m.prev, next)
	m.prev = next
	p := m.Live.point
	m.History = append(m.History, p)
	if len(m.History) > 60 {
		m.History = m.History[1:]
	}
	if r := m.draft; r != nil {
		p.Seconds = time.Since(m.start).Seconds()
		r.observe(m.Live.groups)
		r.Samples = append(r.Samples, p)
		if p.Seconds >= float64(r.Duration)-0.02 {
			if m.Active == "A" {
				m.Runs.A = r
			} else {
				m.Runs.B = r
			}
			m.Changes = changes(m.Runs.A, m.Runs.B)
			m.Active = ""
			m.draft = nil
		}
	}
}
func (m *monitor) serve(host, key string) http.HandlerFunc {
	return func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if q.Host != host || q.URL.Path != "/"+key+"/" || (q.Header.Get("Origin") != "" && q.Header.Get("Origin") != "http://"+host) {
			http.NotFound(w, q)
			return
		}
		if q.Method == "GET" && q.URL.RawQuery == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		m.Lock()
		// Serialize under lock, but never hold the sampling lock during socket writes.
		var body []byte
		defer func() {
			m.Unlock()
			if body != nil {
				w.Write(body)
			}
		}()
		w.Header().Set("Content-Type", "application/json")
		op := q.URL.Query().Get("op")
		if op == "export" && q.Method == "GET" {
			w.Header().Set("Content-Disposition", "attachment; filename=FrameWitness.json")
			body, _ = json.Marshal(m.Runs)
			return
		}
		if op != "state" {
			if q.Method != "POST" || q.Header.Get("X-FrameWitness") != "1" {
				w.WriteHeader(403)
				return
			}
			switch op {
			case "A", "B":
				d, _ := strconv.Atoi(q.URL.Query().Get("seconds"))
				if m.draft != nil || (d != 10 && d != 30 && d != 60) {
					w.WriteHeader(409)
					return
				}
				m.begin(op, d)
			case "mark":
				if m.draft == nil {
					w.WriteHeader(409)
					return
				}
				m.draft.Markers = append(m.draft.Markers, time.Since(m.start).Seconds())
			case "cancel":
				m.draft = nil
				m.Active = ""
			default:
				w.WriteHeader(400)
				return
			}
		}
		view := m.state
		if m.draft != nil {
			view.Elapsed = time.Since(m.start).Seconds()
			if m.Active == "A" {
				view.Runs.A = m.draft
			} else {
				view.Runs.B = m.draft
			}
		}
		body, _ = json.Marshal(view)
	}
}
func main() {
	manual := flag.Bool("no-open", false, "Print link without opening a browser")
	flag.Parse()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	host, key := l.Addr().String(), fmt.Sprintf("%x", rand.Text())
	url := "http://" + host + "/" + key + "/"
	m := monitor{prev: read(), timer: time.NewTicker(time.Second)}
	m.OS = runtime.GOOS
	go func() {
		for range m.timer.C {
			m.tick()
		}
	}()
	fmt.Println(url)
	fmt.Println("FrameWitness | Local only. Keep this window open. Ctrl+C quits and clears both runs.")
	if !*manual {
		go launch(url)
	}
	s := http.Server{Handler: m.serve(host, key), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 30 * time.Second}
	if e = s.Serve(l); e != nil {
		panic(e)
	}
}
