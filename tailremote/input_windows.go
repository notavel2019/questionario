//go:build windows

package main

import (
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	pSendInput    = user32.NewProc("SendInput")
	pSetCursorPos = user32.NewProc("SetCursorPos")
	pSetDPIAware  = user32.NewProc("SetProcessDPIAware")
)

const (
	inputMouse    = 0
	inputKeyboard = 1

	mouseLeftDown   = 0x0002
	mouseLeftUp     = 0x0004
	mouseRightDown  = 0x0008
	mouseRightUp    = 0x0010
	mouseMiddleDown = 0x0020
	mouseMiddleUp   = 0x0040
	mouseWheel      = 0x0800
	mouseHWheel     = 0x1000

	keyUp      = 0x0002
	keyUnicode = 0x0004
	keyExtend  = 0x0001
)

// Layout de INPUT do Win32: type, (padding de alinhamento), união de 3 structs.
type mouseInput struct {
	typ       uint32
	_         [unsafe.Sizeof(uintptr(0)) - 4]byte
	dx, dy    int32
	data      uint32
	flags     uint32
	time      uint32
	extraInfo uintptr
}

type keyInputBase struct {
	typ       uint32
	_         [unsafe.Sizeof(uintptr(0)) - 4]byte
	vk, scan  uint16
	flags     uint32
	time      uint32
	extraInfo uintptr
}

type keyInput struct {
	typ       uint32
	_         [unsafe.Sizeof(uintptr(0)) - 4]byte
	vk, scan  uint16
	flags     uint32
	time      uint32
	extraInfo uintptr
	_         [unsafe.Sizeof(mouseInput{}) - unsafe.Sizeof(keyInputBase{})]byte // iguala ao tamanho de INPUT
}

type winInjector struct {
	mu sync.Mutex
}

// setDPIAware faz o processo enxergar pixels reais em todos os monitores (per-monitor v2 quando disponível),
// para que as coordenadas batam com a captura mesmo com escala de 125%/150%.
func setDPIAware() {
	if p := user32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		if r, _, _ := p.Call(^uintptr(3)); r != 0 { // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
			return
		}
	}
	pSetDPIAware.Call()
}

func NewInjector(display string) (Injector, error) {
	setDPIAware()
	return &winInjector{}, nil
}

func (in *winInjector) send(ptr unsafe.Pointer, size uintptr) {
	pSendInput.Call(1, uintptr(ptr), size)
}

func (in *winInjector) mouse(flags uint32, data int32) {
	m := mouseInput{typ: inputMouse, flags: flags, data: uint32(data)}
	in.send(unsafe.Pointer(&m), unsafe.Sizeof(m))
}

func (in *winInjector) Move(x, y int) {
	in.mu.Lock()
	defer in.mu.Unlock()
	// SetCursorPos aceita coordenadas negativas (monitores à esquerda/acima do principal)
	pSetCursorPos.Call(uintptr(int32(x)), uintptr(int32(y)))
}

func (in *winInjector) Button(b int, down bool) {
	in.mu.Lock()
	defer in.mu.Unlock()
	flags := [][2]uint32{{mouseLeftDown, mouseLeftUp}, {mouseMiddleDown, mouseMiddleUp}, {mouseRightDown, mouseRightUp}}[b%3]
	if down {
		in.mouse(flags[0], 0)
	} else {
		in.mouse(flags[1], 0)
	}
}

func (in *winInjector) Wheel(dx, dy int) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if dy != 0 {
		in.mouse(mouseWheel, int32(-dy*120))
	}
	if dx != 0 {
		in.mouse(mouseHWheel, int32(dx*120))
	}
}

var winVK = map[string]uint16{
	"Enter": 0x0D, "Backspace": 0x08, "Tab": 0x09, "Escape": 0x1B, "Delete": 0x2E,
	"Home": 0x24, "ArrowLeft": 0x25, "ArrowUp": 0x26, "ArrowRight": 0x27, "ArrowDown": 0x28,
	"PageUp": 0x21, "PageDown": 0x22, "End": 0x23, "Insert": 0x2D, "ContextMenu": 0x5D,
	"Shift": 0x10, "Control": 0x11, "Alt": 0x12, "Meta": 0x5B, "CapsLock": 0x14, " ": 0x20,
}

var winExtended = map[uint16]bool{
	0x25: true, 0x26: true, 0x27: true, 0x28: true, 0x21: true, 0x22: true, 0x23: true,
	0x24: true, 0x2D: true, 0x2E: true, 0x5B: true, 0x5D: true,
}

func (in *winInjector) Key(name string, down bool) {
	var vk uint16
	if v, ok := winVK[name]; ok {
		vk = v
	} else if n := fnNumber(name); n > 0 && n <= 24 {
		vk = uint16(0x70 + n - 1)
	} else if len(name) == 1 {
		c := name[0]
		switch {
		case c >= 'a' && c <= 'z':
			vk = uint16(c - 'a' + 'A')
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			vk = uint16(c)
		default:
			in.mu.Lock()
			defer in.mu.Unlock()
			r, _, _ := user32.NewProc("VkKeyScanW").Call(uintptr(c))
			vk = uint16(r & 0xff)
		}
	}
	if vk == 0 {
		return
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	k := keyInput{typ: inputKeyboard, vk: vk}
	if !down {
		k.flags |= keyUp
	}
	if winExtended[vk] {
		k.flags |= keyExtend
	}
	in.send(unsafe.Pointer(&k), unsafe.Sizeof(k))
}

func (in *winInjector) Text(s string) {
	in.mu.Lock()
	defer in.mu.Unlock()
	for _, u := range utf16.Encode([]rune(s)) {
		if u == '\n' {
			k := keyInput{typ: inputKeyboard, vk: 0x0D}
			in.send(unsafe.Pointer(&k), unsafe.Sizeof(k))
			k.flags = keyUp
			in.send(unsafe.Pointer(&k), unsafe.Sizeof(k))
			continue
		}
		for _, f := range []uint32{keyUnicode, keyUnicode | keyUp} {
			k := keyInput{typ: inputKeyboard, scan: u, flags: f}
			in.send(unsafe.Pointer(&k), unsafe.Sizeof(k))
		}
	}
}

func (in *winInjector) Close() {}
