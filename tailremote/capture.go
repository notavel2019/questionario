package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Preset descreve um perfil de qualidade que o celular pode escolher.
type Preset struct {
	Width int // largura máxima do vídeo (nunca amplia além da tela)
	FPS   int
	Kbps  int // teto de bitrate; o x264 usa CRF e só chega nele em cenas com muito movimento
}

var presets = map[string]Preset{
	"low":   {Width: 854, FPS: 24, Kbps: 1200},
	"med":   {Width: 1280, FPS: 30, Kbps: 3500},
	"high":  {Width: 1920, FPS: 30, Kbps: 7000},
	"ultra": {Width: 2560, FPS: 30, Kbps: 14000}, // texto nítido, precisa de Wi-Fi bom
}

// Region é um recorte da tela, normalizado (0..1) em relação ao monitor.
// O celular pede um recorte ao dar zoom: o servidor captura esse pedaço em
// resolução nativa, então o texto continua nítido em vez de esticar pixels.
type Region struct{ X, Y, W, H float64 }

var fullRegion = Region{0, 0, 1, 1}

func (r Region) isFull() bool { return r.X <= 0.001 && r.Y <= 0.001 && r.W >= 0.999 && r.H >= 0.999 }

func (r Region) valid() bool {
	return r.W >= 0.04 && r.H >= 0.04 && r.X >= 0 && r.Y >= 0 && r.X+r.W <= 1.0001 && r.Y+r.H <= 1.0001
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
	cfg      *Config
	monitors []Monitor

	mu      sync.Mutex
	clients map[*Client]struct{}
	preset  string
	mon     int
	region  Region
	cancel  context.CancelFunc
	gen     int
}

func NewCapture(cfg *Config) *Capture {
	c := &Capture{cfg: cfg, clients: map[*Client]struct{}{}, preset: cfg.Preset, region: fullRegion}
	if cfg.Test {
		c.monitors = finalizeMonitors([]Monitor{
			{Name: "teste-1", X: 0, Y: 0, W: 1920, H: 1080, Primary: true},
			{Name: "teste-2", X: 1920, Y: 0, W: 1280, H: 720},
		})
	} else {
		c.monitors = ListMonitors(cfg.Display)
	}
	c.mon = defaultMonitor(c.monitors)
	if cfg.Monitor > 0 && cfg.Monitor <= len(c.monitors) {
		c.mon = cfg.Monitor - 1
	}
	for _, m := range c.monitors {
		log.Printf("monitor: %s (%s)", m.Label, m.Name)
	}
	return c
}

func (c *Capture) Monitors() []Monitor { return c.monitors }

// Current devolve o monitor selecionado (nil se a plataforma não lista monitores).
func (c *Capture) Current() (int, *Monitor) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.currentLocked()
}

func (c *Capture) currentLocked() (int, *Monitor) {
	if c.mon >= 0 && c.mon < len(c.monitors) {
		m := c.monitors[c.mon]
		return c.mon, &m
	}
	return 0, nil
}

func (c *Capture) Add(cl *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clients[cl] = struct{}{}
	c.region = fullRegion // o cliente novo começa vendo a tela inteira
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

// SetMonitor escolhe qual tela transmitir (somente uma por vez). Volta à tela inteira.
func (c *Capture) SetMonitor(i int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i < 0 || i >= len(c.monitors) {
		return false
	}
	if c.mon == i && c.region.isFull() {
		return true
	}
	c.mon, c.region = i, fullRegion
	if len(c.clients) > 0 {
		c.restartLocked()
	}
	return true
}

// SetRegion define o recorte capturado (zoom nítido). Região inválida volta à tela inteira.
func (c *Capture) SetRegion(r Region) {
	if !r.valid() {
		r = fullRegion
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if r == c.region {
		return
	}
	c.region = r
	if len(c.clients) > 0 {
		c.restartLocked()
	}
}

func (c *Capture) startLocked() {
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.gen++
	for cl := range c.clients {
		cl.needKey = true
	}
	_, mon := c.currentLocked()
	go c.run(ctx, c.gen, presets[c.preset], mon, c.region)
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

// regionHeader serializa a região de um quadro: 4 × uint16 (fração de 65535).
func regionHeader(r Region) []byte {
	b := make([]byte, 8)
	for i, v := range []float64{r.X, r.Y, r.W, r.H} {
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		binary.BigEndian.PutUint16(b[i*2:], uint16(v*65535+0.5))
	}
	return b
}

func (c *Capture) broadcast(gen int, au []byte, key bool, reg Region) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen {
		return
	}
	// mensagem: [flags][região 8 bytes][quadro H.264]
	msg := make([]byte, 9+len(au))
	if key {
		msg[0] = 1
	}
	copy(msg[1:9], regionHeader(reg))
	copy(msg[9:], au)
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

func even(v int) int { return v &^ 1 }

// cropFor calcula o recorte em pixels (pares) e a região realmente capturada.
func cropFor(r Region, mw, mh int) (cw, ch, cx, cy int, actual Region) {
	cw, ch = even(int(r.W*float64(mw))), even(int(r.H*float64(mh)))
	if cw < 64 {
		cw = even(min(64, mw))
	}
	if ch < 64 {
		ch = even(min(64, mh))
	}
	cx, cy = even(int(r.X*float64(mw))), even(int(r.Y*float64(mh)))
	if cx+cw > mw {
		cx = even(mw - cw)
	}
	if cy+ch > mh {
		cy = even(mh - ch)
	}
	return cw, ch, cx, cy, Region{float64(cx) / float64(mw), float64(cy) / float64(mh), float64(cw) / float64(mw), float64(ch) / float64(mh)}
}

// inputArgs monta a entrada do ffmpeg para capturar UM monitor (ou a tela toda se desconhecido).
func (c *Capture) inputArgs(fps int, mon *Monitor) []string {
	f := strconv.Itoa(fps)
	size := ""
	if mon != nil && mon.W > 0 {
		size = fmt.Sprintf("%dx%d", mon.W, mon.H)
	}
	switch {
	case c.cfg.Test:
		if size == "" {
			size = "1920x1080"
		}
		return []string{"-re", "-f", "lavfi", "-i", "testsrc2=size=" + size + ":rate=" + f}
	case runtime.GOOS == "windows":
		a := []string{"-f", "gdigrab", "-framerate", f, "-draw_mouse", b2s(c.cfg.Cursor)}
		if mon != nil && mon.W > 0 {
			a = append(a, "-offset_x", strconv.Itoa(mon.X), "-offset_y", strconv.Itoa(mon.Y), "-video_size", size)
		}
		return append(a, "-i", "desktop")
	case runtime.GOOS == "darwin":
		return []string{"-f", "avfoundation", "-framerate", f, "-capture_cursor", b2s(c.cfg.Cursor), "-i", c.cfg.MacInput}
	default:
		a := []string{"-f", "x11grab", "-framerate", f, "-draw_mouse", b2s(c.cfg.Cursor)}
		in := c.cfg.Display
		if mon != nil && mon.W > 0 {
			a = append(a, "-video_size", size)
			in = fmt.Sprintf("%s+%d,%d", strings.TrimSuffix(in, ".0"), mon.X, mon.Y)
		}
		return append(a, "-i", in)
	}
}

// ffmpegArgs devolve os argumentos e a região efetivamente capturada.
func (c *Capture) ffmpegArgs(p Preset, mon *Monitor, reg Region) ([]string, Region) {
	a := []string{"-hide_banner", "-loglevel", "warning", "-fflags", "nobuffer", "-flags", "low_delay"}
	a = append(a, c.inputArgs(p.FPS, mon)...)

	actual := fullRegion
	var filters []string
	if !reg.isFull() {
		if mon != nil && mon.W > 0 {
			cw, ch, cx, cy, act := cropFor(reg, mon.W, mon.H)
			actual = act
			filters = append(filters, fmt.Sprintf("crop=%d:%d:%d:%d", cw, ch, cx, cy))
		} else {
			actual = reg
			filters = append(filters, fmt.Sprintf("crop=w='trunc(iw*%.5f/2)*2':h='trunc(ih*%.5f/2)*2':x='trunc(iw*%.5f/2)*2':y='trunc(ih*%.5f/2)*2'", reg.W, reg.H, reg.X, reg.Y))
		}
	}
	// Reduz só se a imagem for maior que o preset (nunca amplia). Lanczos mantém o texto legível;
	// matriz BT.709 explícita para as cores baterem com o que o navegador assume.
	filters = append(filters,
		fmt.Sprintf("scale=w='min(%d,iw)':h=-2:flags=lanczos+accurate_rnd:out_color_matrix=bt709:out_range=tv", p.Width),
		"format=yuv420p")
	a = append(a, "-vf", strings.Join(filters, ","))

	k := strconv.Itoa(p.Kbps)
	buf := strconv.Itoa(p.Kbps / 2)
	gop := strconv.Itoa(p.FPS) // keyframe a cada ~1s
	switch c.cfg.Encoder {
	case "nvenc":
		a = append(a, "-c:v", "h264_nvenc", "-preset", "p3", "-tune", "ll", "-rc", "vbr", "-cq", "21", "-bf", "0",
			"-profile:v", "high", "-b:v", k+"k", "-maxrate", k+"k", "-bufsize", buf+"k", "-g", gop, "-forced-idr", "1")
	case "qsv":
		a = append(a, "-c:v", "h264_qsv", "-preset", "veryfast", "-look_ahead", "0", "-bf", "0",
			"-profile:v", "high", "-b:v", k+"k", "-maxrate", k+"k", "-g", gop)
	case "amf":
		a = append(a, "-c:v", "h264_amf", "-usage", "ultralowlatency", "-quality", "balanced", "-bf", "0",
			"-profile:v", "high", "-b:v", k+"k", "-maxrate", k+"k", "-g", gop)
	case "videotoolbox":
		a = append(a, "-c:v", "h264_videotoolbox", "-realtime", "1", "-profile:v", "high",
			"-b:v", k+"k", "-g", gop)
	default: // x264: CRF mantém texto nítido em tela parada; maxrate protege a rede em cenas com movimento
		a = append(a, "-c:v", "libx264", "-preset", c.cfg.X264Preset, "-tune", "zerolatency",
			"-profile:v", "high", "-crf", "20", "-maxrate", k+"k", "-bufsize", buf+"k",
			"-g", gop, "-keyint_min", gop, "-sc_threshold", "0", "-threads", "4")
	}
	a = append(a, "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv")
	// SPS/PPS em todo keyframe e delimitador de quadro (AUD) para separar os quadros.
	a = append(a, "-bsf:v", "dump_extra=freq=keyframe,h264_metadata=aud=insert",
		"-flush_packets", "1", "-f", "h264", "pipe:1")
	return a, actual
}

func b2s(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// ffmpegCmd cria o comando já com o ambiente certo. No Windows, __COMPAT_LAYER marca o ffmpeg
// como "ciente de DPI": sem isso o gdigrab captura a tela já reduzida (borrada) em monitores com escala > 100%.
func (c *Capture) ffmpegCmd(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.cfg.FFmpeg, args...)
	if runtime.GOOS == "windows" {
		cmd.Env = append(os.Environ(), "__COMPAT_LAYER=HIGHDPIAWARE")
		hideConsole(cmd)
	}
	return cmd
}

func (c *Capture) run(ctx context.Context, gen int, p Preset, mon *Monitor, reg Region) {
	for ctx.Err() == nil {
		args, actual := c.ffmpegArgs(p, mon, reg)
		cmd := c.ffmpegCmd(ctx, args)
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
		name := "tela"
		if mon != nil {
			name = mon.Label
		}
		log.Printf("captura: %s · %dpx %dfps ≤%dkbps · recorte %.0f%% (%s)", name, p.Width, p.FPS, p.Kbps, actual.W*actual.H*100, c.cfg.Encoder)
		splitAccessUnits(out, func(au []byte, key bool) { c.broadcast(gen, au, key, actual) })
		_ = cmd.Wait()
		if ctx.Err() != nil {
			return
		}
		log.Printf("ffmpeg terminou; reiniciando em 1s")
		time.Sleep(time.Second)
	}
}

// Thumb captura um único quadro (JPEG) de um monitor, para a tela de escolha no celular.
func (c *Capture) Thumb(i int) ([]byte, error) {
	if i < 0 || i >= len(c.monitors) {
		return nil, fmt.Errorf("monitor inexistente")
	}
	mon := c.monitors[i]
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	args := []string{"-hide_banner", "-loglevel", "error"}
	args = append(args, c.inputArgs(5, &mon)...)
	args = append(args, "-frames:v", "1", "-vf", "scale=480:-2:flags=bicubic", "-q:v", "4", "-f", "mjpeg", "pipe:1")
	cmd := c.ffmpegCmd(ctx, args)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil || out.Len() == 0 {
		return nil, fmt.Errorf("miniatura: %v", err)
	}
	return out.Bytes(), nil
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
