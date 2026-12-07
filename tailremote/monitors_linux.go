package main

import (
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"
)

// ListMonitors lista os monitores ativos via RandR 1.5; sem RandR devolve a tela inteira.
func ListMonitors(display string) []Monitor {
	c, err := xgb.NewConnDisplay(display)
	if err != nil {
		return nil
	}
	defer c.Close()
	scr := xproto.Setup(c).DefaultScreen(c)
	whole := []Monitor{{Name: "tela", W: int(scr.WidthInPixels), H: int(scr.HeightInPixels), Primary: true}}
	if randr.Init(c) != nil {
		return finalizeMonitors(whole)
	}
	r, err := randr.GetMonitors(c, scr.Root, true).Reply()
	if err != nil || len(r.Monitors) == 0 {
		return finalizeMonitors(whole)
	}
	var out []Monitor
	for _, m := range r.Monitors {
		name := ""
		if a, err := xproto.GetAtomName(c, m.Name).Reply(); err == nil {
			name = a.Name
		}
		out = append(out, Monitor{Name: name, X: int(m.X), Y: int(m.Y), W: int(m.Width), H: int(m.Height), Primary: m.Primary})
	}
	return finalizeMonitors(out)
}
