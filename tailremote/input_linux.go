package main

import (
	"fmt"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
)

// x11Injector usa a extensão XTEST via protocolo X11 puro (sem xdotool, sem cgo).
type x11Injector struct {
	mu     sync.Mutex
	c      *xgb.Conn
	root   xproto.Window
	w, h   int
	min    xproto.Keycode
	max    xproto.Keycode
	perKey int
	syms   []xproto.Keysym
	lookup map[xproto.Keysym]keyPos
}

type keyPos struct {
	kc    xproto.Keycode
	shift bool
}

func NewInjector(display string) (Injector, error) {
	c, err := xgb.NewConnDisplay(display)
	if err != nil {
		return nil, err
	}
	if err := xtest.Init(c); err != nil {
		return nil, fmt.Errorf("extensão XTEST indisponível: %w", err)
	}
	setup := xproto.Setup(c)
	scr := setup.DefaultScreen(c)
	in := &x11Injector{c: c, root: scr.Root, w: int(scr.WidthInPixels), h: int(scr.HeightInPixels),
		min: setup.MinKeycode, max: setup.MaxKeycode}
	if err := in.loadKeymap(); err != nil {
		return nil, err
	}
	return in, nil
}

func (in *x11Injector) loadKeymap() error {
	n := byte(in.max - in.min + 1)
	r, err := xproto.GetKeyboardMapping(in.c, in.min, n).Reply()
	if err != nil {
		return err
	}
	in.perKey = int(r.KeysymsPerKeycode)
	in.syms = r.Keysyms
	in.lookup = map[xproto.Keysym]keyPos{}
	for i := 0; i < int(n); i++ {
		for col := 0; col < 2 && col < in.perKey; col++ { // colunas 0 e 1 (normal e shift)
			s := in.syms[i*in.perKey+col]
			if s == 0 {
				continue
			}
			if _, ok := in.lookup[s]; !ok {
				in.lookup[s] = keyPos{kc: in.min + xproto.Keycode(i), shift: col == 1}
			}
		}
	}
	return nil
}

func (in *x11Injector) fake(typ byte, detail byte, x, y int16) {
	_ = xtest.FakeInputChecked(in.c, typ, detail, 0, in.root, x, y, 0)
}

func (in *x11Injector) Move(x, y int) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= in.w {
		x = in.w - 1
	}
	if y >= in.h {
		y = in.h - 1
	}
	in.fake(xproto.MotionNotify, 0, int16(x), int16(y))
}

func (in *x11Injector) Button(b int, down bool) {
	in.mu.Lock()
	defer in.mu.Unlock()
	btn := byte([]int{1, 2, 3}[b%3]) // X11: 1 esq, 2 meio, 3 dir
	t := byte(xproto.ButtonRelease)
	if down {
		t = xproto.ButtonPress
	}
	in.fake(t, btn, 0, 0)
}

func (in *x11Injector) Wheel(dx, dy int) {
	in.mu.Lock()
	defer in.mu.Unlock()
	click := func(btn byte, n int) {
		for i := 0; i < n; i++ {
			in.fake(xproto.ButtonPress, btn, 0, 0)
			in.fake(xproto.ButtonRelease, btn, 0, 0)
		}
	}
	switch {
	case dy > 0:
		click(5, dy)
	case dy < 0:
		click(4, -dy)
	}
	switch {
	case dx > 0:
		click(7, dx)
	case dx < 0:
		click(6, -dx)
	}
}

var x11Special = map[string]xproto.Keysym{
	"Enter": 0xff0d, "Backspace": 0xff08, "Tab": 0xff09, "Escape": 0xff1b, "Delete": 0xffff,
	"Home": 0xff50, "ArrowLeft": 0xff51, "ArrowUp": 0xff52, "ArrowRight": 0xff53, "ArrowDown": 0xff54,
	"PageUp": 0xff55, "PageDown": 0xff56, "End": 0xff57, "Insert": 0xff63, "ContextMenu": 0xff67,
	"Shift": 0xffe1, "Control": 0xffe3, "Alt": 0xffe9, "Meta": 0xffeb, "CapsLock": 0xffe5,
}

func runeKeysym(r rune) xproto.Keysym {
	if r < 0x100 {
		return xproto.Keysym(r)
	}
	return xproto.Keysym(0x01000000 | uint32(r))
}

func (in *x11Injector) keysymFor(name string) (xproto.Keysym, bool) {
	if s, ok := x11Special[name]; ok {
		return s, true
	}
	if n := fnNumber(name); n > 0 {
		return xproto.Keysym(0xffbe + n - 1), true
	}
	if r, size := utf8.DecodeRuneInString(name); size == len(name) && r != utf8.RuneError {
		return runeKeysym(r), true
	}
	return 0, false
}

func (in *x11Injector) Key(name string, down bool) {
	sym, ok := in.keysymFor(name)
	if !ok {
		return
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	pos, ok := in.lookup[sym]
	if !ok {
		return
	}
	in.keyEvent(pos, down)
}

func (in *x11Injector) keyEvent(pos keyPos, down bool) {
	shiftKC := in.lookup[0xffe1].kc
	t := byte(xproto.KeyRelease)
	if down {
		t = xproto.KeyPress
	}
	if down && pos.shift && shiftKC != 0 {
		in.fake(xproto.KeyPress, byte(shiftKC), 0, 0)
	}
	in.fake(t, byte(pos.kc), 0, 0)
	if !down && pos.shift && shiftKC != 0 {
		in.fake(xproto.KeyRelease, byte(shiftKC), 0, 0)
	}
}

func (in *x11Injector) Text(s string) {
	in.mu.Lock()
	defer in.mu.Unlock()
	for _, r := range s {
		sym := runeKeysym(r)
		if r == '\n' {
			sym = 0xff0d
		}
		if pos, ok := in.lookup[sym]; ok {
			in.keyEvent(pos, true)
			in.keyEvent(pos, false)
			continue
		}
		in.typeViaSpare(sym) // caractere fora do layout (ç, ã, emoji...)
	}
}

// typeViaSpare mapeia temporariamente o keysym num keycode livre, digita e restaura.
func (in *x11Injector) typeViaSpare(sym xproto.Keysym) {
	spare := in.max
	idx := int(spare-in.min) * in.perKey
	orig := append([]xproto.Keysym(nil), in.syms[idx:idx+in.perKey]...)
	tmp := make([]xproto.Keysym, in.perKey)
	for i := range tmp {
		tmp[i] = sym
	}
	_ = xproto.ChangeKeyboardMappingChecked(in.c, 1, spare, byte(in.perKey), tmp).Check()
	time.Sleep(15 * time.Millisecond)
	in.fake(xproto.KeyPress, byte(spare), 0, 0)
	in.fake(xproto.KeyRelease, byte(spare), 0, 0)
	time.Sleep(15 * time.Millisecond)
	_ = xproto.ChangeKeyboardMappingChecked(in.c, 1, spare, byte(in.perKey), orig).Check()
}

func (in *x11Injector) Close() { in.c.Close() }
