package main

import "sort"

type identity struct{ pid, birth uint64 }
type counter struct {
	name  string
	ticks uint64
}
type raw struct {
	total, idle uint64
	ram         *float64
	procs       map[identity]counter
}
type process struct {
	Name string
	PID  uint64
	CPU  float64
}
type point struct {
	Seconds  float64
	CPU, RAM *float64
}
type snapshot struct {
	point
	Top    []process
	groups map[string]float64
}

func percent(n, d uint64) *float64 {
	if d == 0 || n > d {
		return nil
	}
	p := 100 * float64(n) / float64(d)
	return &p
}
func delta(a, b raw) snapshot {
	s := snapshot{point: point{RAM: b.ram}, Top: []process{}, groups: map[string]float64{}}
	if a.total == 0 || b.total <= a.total || b.idle < a.idle {
		return s
	}
	dt, di := b.total-a.total, b.idle-a.idle
	if di > dt {
		return s
	}
	s.CPU = percent(dt-di, dt)
	for id, p := range b.procs {
		old, ok := a.procs[id]
		if !ok || p.ticks < old.ticks || p.name != old.name {
			continue
		}
		if v := percent(p.ticks-old.ticks, dt); v != nil {
			s.groups[p.name] += *v
			s.Top = append(s.Top, process{p.name, id.pid, *v})
		}
	}
	sort.Slice(s.Top, func(i, j int) bool {
		a, b := s.Top[i], s.Top[j]
		if a.CPU == b.CPU {
			return a.PID < b.PID
		}
		return a.CPU > b.CPU
	})
	if len(s.Top) > 6 {
		s.Top = s.Top[:6]
	}
	return s
}
