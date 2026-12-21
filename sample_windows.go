package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var groups = kernel.NewProc("GetActiveProcessorGroupCount")
var times = kernel.NewProc("GetSystemTimes")
var memory = kernel.NewProc("GlobalMemoryStatusEx")

func launch(url string)               { exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Run() }
func ticks(t syscall.Filetime) uint64 { return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime) }
func read() raw {
	r := raw{procs: map[identity]counter{}}
	var m struct {
		size, load       uint32
		total, available uint64
		rest             [5]uint64
	}
	m.size = uint32(unsafe.Sizeof(m))
	if ok, _, _ := memory.Call(uintptr(unsafe.Pointer(&m))); ok != 0 {
		r.ram = percent(m.total-m.available, m.total)
	}
	if n, _, _ := groups.Call(); n != 1 {
		return r
	}
	var idle, k, u syscall.Filetime
	if ok, _, _ := times.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u))); ok == 0 {
		return r
	}
	r.total = ticks(k) + ticks(u)
	r.idle = ticks(idle)
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return r
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err := syscall.Process32First(h, &p); err == nil; err = syscall.Process32Next(h, &p) {
		if p.ProcessID == 0 {
			continue
		}
		handle, e := syscall.OpenProcess(0x1000, false, p.ProcessID)
		if e != nil {
			continue
		}
		var born, end syscall.Filetime
		e = syscall.GetProcessTimes(handle, &born, &end, &k, &u)
		syscall.CloseHandle(handle)
		if e == nil {
			r.procs[identity{uint64(p.ProcessID), ticks(born)}] = counter{syscall.UTF16ToString(p.ExeFile[:]), ticks(k) + ticks(u)}
		}
	}
	return r
}
