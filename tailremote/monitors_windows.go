//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

type winRect struct{ Left, Top, Right, Bottom int32 }

type monitorInfoEx struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
	Device  [32]uint16
}

// ListMonitors usa EnumDisplayMonitors; as coordenadas são do desktop virtual
// (podem ser negativas para monitores à esquerda/acima do principal).
func ListMonitors(display string) []Monitor {
	setDPIAware()
	enum := user32.NewProc("EnumDisplayMonitors")
	getInfo := user32.NewProc("GetMonitorInfoW")
	var out []Monitor
	cb := syscall.NewCallback(func(h, hdc, rc, lparam uintptr) uintptr {
		mi := monitorInfoEx{Size: uint32(unsafe.Sizeof(monitorInfoEx{}))}
		if r, _, _ := getInfo.Call(h, uintptr(unsafe.Pointer(&mi))); r != 0 {
			out = append(out, Monitor{
				Name:    syscall.UTF16ToString(mi.Device[:]),
				X:       int(mi.Monitor.Left),
				Y:       int(mi.Monitor.Top),
				W:       int(mi.Monitor.Right - mi.Monitor.Left),
				H:       int(mi.Monitor.Bottom - mi.Monitor.Top),
				Primary: mi.Flags&1 != 0,
			})
		}
		return 1
	})
	enum.Call(0, 0, cb, 0)
	if len(out) == 0 {
		return nil
	}
	return finalizeMonitors(out)
}
