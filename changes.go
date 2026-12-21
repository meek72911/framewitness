package main

import (
	"math"
	"sort"
)

// The unexported run field keeps local process summaries outside the report schema.
type observed struct {
	Sum float64
	N   int
}
type change struct {
	Name string
	A, B observed
}

func (r *run) observe(groups map[string]float64) {
	if r.local == nil {
		r.local = make(map[string]observed)
	}
	for name, v := range groups {
		x := r.local[name]
		x.Sum += v
		x.N++
		r.local[name] = x
	}
}

func rank(c change) float64 {
	if c.A.N == 0 {
		return c.B.Sum / float64(c.B.N)
	}
	if c.B.N == 0 {
		return c.A.Sum / float64(c.A.N)
	}
	return math.Abs(c.B.Sum/float64(c.B.N) - c.A.Sum/float64(c.A.N))
}

func changes(a, b *run) []change {
	if a == nil || b == nil {
		return nil
	}
	var out []change
	for name, x := range a.local {
		out = append(out, change{name, x, b.local[name]})
	}
	for name, y := range b.local {
		if _, ok := a.local[name]; !ok {
			out = append(out, change{name, observed{}, y})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		x, y := rank(out[i]), rank(out[j])
		if x == y {
			return out[i].Name < out[j].Name
		}
		return x > y
	})
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}
