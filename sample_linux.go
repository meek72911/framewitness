package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func launch(url string)            { exec.Command("xdg-open", url).Run() }
func num(s string) (uint64, error) { return strconv.ParseUint(s, 10, 64) }
func file(p string) string         { b, _ := os.ReadFile(p); return string(b) }
func read() raw {
	r := raw{procs: map[identity]counter{}}
	mem := map[string]uint64{}
	for _, line := range strings.Split(file("/proc/meminfo"), "\n") {
		f := strings.Fields(line)
		if len(f) > 1 {
			if v, e := num(f[1]); e == nil {
				mem[f[0]] = v
			}
		}
	}
	if a, ok := mem["MemAvailable:"]; ok {
		t := mem["MemTotal:"]
		r.ram = percent(t-a, t)
	}
	fields := strings.Fields(strings.SplitN(file("/proc/stat"), "\n", 2)[0])
	if len(fields) < 9 {
		return r
	}
	for i, s := range fields[1:9] {
		v, e := num(s)
		if e != nil {
			r.total = 0
			return r
		}
		r.total += v
		if i == 3 || i == 4 {
			r.idle += v
		}
	}
	entries, _ := os.ReadDir("/proc")
	for _, entry := range entries {
		pid, e := num(entry.Name())
		if e != nil {
			continue
		}
		line := file("/proc/" + entry.Name() + "/stat")
		i, j := strings.IndexByte(line, '('), strings.LastIndexByte(line, ')')
		if i < 0 || j <= i {
			continue
		}
		f := strings.Fields(line[j+1:])
		if len(f) < 20 {
			continue
		}
		u, e1 := num(f[11])
		k, e2 := num(f[12])
		born, e3 := num(f[19])
		if e1 == nil && e2 == nil && e3 == nil {
			r.procs[identity{pid, born}] = counter{line[i+1 : j], u + k}
		}
	}
	return r
}
