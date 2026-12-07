package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// Preset descreve um perfil de qualidade que o celular pode escolher.
type Preset struct {
	Width int // largura máxima do vídeo
	FPS   int
	Kbps  int
}

var presets = map[string]Preset{
	"low":  {Width: 854, FPS: 24, Kbps: 900},
	"med":  {Width: 1280, FPS: 30, Kbps: 2500},
	"high": {Width: 1920, FPS: 60, Kbps: 6000},
}

// Client é um espectador conectado. Os quadros chegam por ch; se o celular
// não acompanha, quadros são descartados até o próximo keyframe, o que mantém
// a latência baixa em vez de acumular fila.
type Client struct {
	ch      chan []byte
	needKey bool
}

func newClient() *Client { return &Client{ch: make(chan []byte, 4), needKey: true} }

type Capture struct {
	cfg *Config

	mu      sync.Mutex
	clients map[*Client]struct{}
	preset  string
	cancel  context.CancelFunc
	gen     int
}

func NewCapture(cfg *Config) *Capture {
	return &Capture{cfg: cfg, clients: map[*Client]struct{}{}, preset: cfg.Preset}
}

func (c *Capture) Add(cl *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clients[cl] = struct{}{}
	if len(c.clients) == 1 {
		c.startLocked()
	} else {
		// Cliente novo precisa de um keyframe: reinicia o encoder (barato com gop curto).
		c.restartLocked()
	}
}

func (c *Capture) Remove(cl *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.clients, cl)
	if len(c.clients) == 0 {
		c.stopLocked()
	}
}

func (c *Capture) SetPreset(name string) {
	if _, ok := presets[name]; !ok {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.preset == name {
		return
	}
	c.preset = name
	if len(c.clients) > 0 {
		c.restartLocked()
	}
}

func (c *Capture) Preset() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.preset
}

func (c *Capture) startLocked() {
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.gen++
	for cl := range c.clients {
		cl.needKey = true
	}
	go c.run(ctx, c.gen, presets[c.preset])
}

func (c *Capture) stopLocked() {
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
}

func (c *Capture) restartLocked() {
	c.stopLocked()
	c.startLocked()
}

func (c *Capture) broadcast(gen int, au []byte, key bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen {
		return
	}
	msg := make([]byte, 1+len(au))
	if key {
		msg[0] = 1
	}
	copy(msg[1:], au)
	for cl := range c.clients {
		if cl.needKey && !key {
			continue
		}
		select {
		case cl.ch <- msg:
			if key {
				cl.needKey = false
			}
		default:
			cl.needKey = true // fila cheia: descarta até o próximo keyframe
		}
	}
}

func (c *Capture) ffmpegArgs(p Preset) []string {
	a := []string{"-hide_banner", "-loglevel", "warning", "-fflags", "nobuffer", "-flags", "low_delay"}
	fps := strconv.Itoa(p.FPS)

	switch {
	case c.cfg.Test:
		a = append(a, "-re", "-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate="+fps)
	case runtime.GOOS == "windows":
		a = append(a, "-f", "gdigrab", "-framerate", fps, "-draw_mouse", b2s(c.cfg.Cursor), "-i", "desktop")
	case runtime.GOOS == "darwin":
		a = append(a, "-f", "avfoundation", "-framerate", fps, "-capture_cursor", b2s(c.cfg.Cursor), "-i", c.cfg.MacInput)
	default:
		a = append(a, "-f", "x11grab", "-framerate", fps, "-draw_mouse", b2s(c.cfg.Cursor), "-i", c.cfg.Display)
	}

	// Reduz para a largura do preset (nunca amplia) e converte para yuv420p.
	a = append(a, "-vf", fmt.Sprintf("scale='min(%d,iw)':-2:flags=fast_bilinear,format=yuv420p", p.Width))

	k := strconv.Itoa(p.Kbps)
	buf := strconv.Itoa(p.Kbps / 2)
	gop := strconv.Itoa(p.FPS) // keyframe a cada ~1s
	switch c.cfg.Encoder {
	case "nvenc":
		a = append(a, "-c:v", "h264_nvenc", "-preset", "p1", "-tune", "ll", "-rc", "cbr", "-bf", "0",
			"-profile:v", "main", "-b:v", k+"k", "-maxrate", k+"k", "-bufsize", buf+"k", "-g", gop, "-forced-idr", "1")
	case "qsv":
		a = append(a, "-c:v", "h264_qsv", "-preset", "veryfast", "-look_ahead", "0", "-bf", "0",
			"-profile:v", "main", "-b:v", k+"k", "-maxrate", k+"k", "-g", gop)
	case "amf":
		a = append(a, "-c:v", "h264_amf", "-usage", "ultralowlatency", "-bf", "0",
			"-profile:v", "main", "-b:v", k+"k", "-maxrate", k+"k", "-g", gop)
	case "videotoolbox":
		a = append(a, "-c:v", "h264_videotoolbox", "-realtime", "1", "-profile:v", "main",
			"-b:v", k+"k", "-g", gop)
	default: // x264
		a = append(a, "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency",
			"-profile:v", "main", "-b:v", k+"k", "-maxrate", k+"k", "-bufsize", buf+"k",
			"-g", gop, "-keyint_min", gop, "-sc_threshold", "0", "-threads", "4")
	}
	// SPS/PPS em todo keyframe e delimitador de quadro (AUD) para separar os quadros.
	a = append(a, "-bsf:v", "dump_extra=freq=keyframe,h264_metadata=aud=insert",
		"-flush_packets", "1", "-f", "h264", "pipe:1")
	return a
}

func b2s(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func (c *Capture) run(ctx context.Context, gen int, p Preset) {
	for ctx.Err() == nil {
		args := c.ffmpegArgs(p)
		cmd := exec.CommandContext(ctx, c.cfg.FFmpeg, args...)
		cmd.Stderr = os.Stderr
		out, err := cmd.StdoutPipe()
		if err != nil {
			log.Printf("ffmpeg pipe: %v", err)
			return
		}
		if err := cmd.Start(); err != nil {
			log.Printf("não consegui iniciar o ffmpeg (%s): %v", c.cfg.FFmpeg, err)
			time.Sleep(2 * time.Second)
			continue
		}
		log.Printf("captura iniciada: %dpx %dfps %dkbps (%s)", p.Width, p.FPS, p.Kbps, c.cfg.Encoder)
		splitAccessUnits(out, func(au []byte, key bool) { c.broadcast(gen, au, key) })
		_ = cmd.Wait()
		if ctx.Err() != nil {
			return
		}
		log.Printf("ffmpeg terminou; reiniciando em 1s")
		time.Sleep(time.Second)
	}
}

// splitAccessUnits lê um fluxo H.264 Annex B e entrega um quadro (access unit)
// por chamada. Cada quadro começa com um NAL AUD (tipo 9), inserido pelo bsf.
func splitAccessUnits(r io.Reader, emit func(au []byte, key bool)) {
	buf := make([]byte, 0, 1<<20)
	tmp := make([]byte, 256<<10)
	for {
		n, err := r.Read(tmp)
		buf = append(buf, tmp[:n]...)
		for {
			// procura o segundo AUD: tudo antes dele é um quadro completo
			first := indexAUD(buf, 0)
			if first < 0 {
				break
			}
			second := indexAUD(buf, first+4)
			if second < 0 {
				break
			}
			au := buf[first:second]
			emit(au, hasIDR(au))
			buf = append(buf[:0], buf[second:]...)
		}
		if err != nil {
			return
		}
	}
}

// indexAUD acha o início (start code) do próximo NAL AUD a partir de from.
func indexAUD(b []byte, from int) int {
	for i := from; i+4 < len(b); {
		j := bytes.Index(b[i:], []byte{0, 0, 1})
		if j < 0 {
			return -1
		}
		p := i + j
		if p+3 < len(b) && b[p+3]&0x1f == 9 {
			if p > 0 && b[p-1] == 0 { // start code de 4 bytes
				p--
			}
			return p
		}
		i = p + 3
	}
	return -1
}

func hasIDR(au []byte) bool {
	for i := 0; ; {
		j := bytes.Index(au[i:], []byte{0, 0, 1})
		if j < 0 || i+j+3 >= len(au) {
			return false
		}
		t := au[i+j+3] & 0x1f
		if t == 5 {
			return true
		}
		if t == 1 { // slice não-IDR: o resto não importa
			return false
		}
		i += j + 3
	}
}
