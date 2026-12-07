package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
)

//go:embed web/index.html
var indexHTML []byte

type Config struct {
	Addr       string
	Preset     string
	Encoder    string
	FFmpeg     string
	Display    string
	MacInput   string
	Cursor     bool
	Monitor    int
	X264Preset string
	NoOpen     bool
	QRPort     string
	Test       bool
	ViewOnly   bool
	AllowAny   bool
	PlainTCP   bool
	Cert       string
	Key        string
	Token      string
}

func main() {
	cfg := &Config{}
	flag.StringVar(&cfg.Addr, "addr", ":8443", "endereço de escuta")
	flag.StringVar(&cfg.Preset, "quality", "high", "qualidade inicial: low | med | high | ultra")
	flag.StringVar(&cfg.Encoder, "enc", "x264", "encoder: x264 | nvenc | qsv | amf | videotoolbox")
	flag.StringVar(&cfg.FFmpeg, "ffmpeg", "ffmpeg", "caminho do ffmpeg")
	flag.StringVar(&cfg.Display, "display", os.Getenv("DISPLAY"), "display X11 (Linux)")
	flag.StringVar(&cfg.MacInput, "mac-input", "1:none", "dispositivo avfoundation (macOS)")
	flag.IntVar(&cfg.Monitor, "monitor", 0, "monitor inicial (1, 2, ...); padrão: o principal")
	flag.StringVar(&cfg.X264Preset, "x264-preset", "superfast", "velocidade do x264 (ultrafast = menos CPU, superfast = texto mais nítido)")
	version := flag.Bool("version", false, "mostra a versão e sai")
	flag.BoolVar(&cfg.Cursor, "cursor", false, "desenhar o cursor real do PC no vídeo")
	flag.BoolVar(&cfg.NoOpen, "no-open", false, "não abrir a página do QR Code no navegador")
	flag.StringVar(&cfg.QRPort, "qr-port", "8480", "porta da página do QR Code (somente localhost)")
	flag.BoolVar(&cfg.Test, "test", false, "usa uma imagem de teste em vez da tela")
	flag.BoolVar(&cfg.ViewOnly, "view-only", false, "só visualizar, sem controlar")
	flag.BoolVar(&cfg.AllowAny, "allow-any-ip", false, "aceitar conexões de qualquer IP (padrão: só LAN/Tailscale/localhost)")
	flag.BoolVar(&cfg.PlainTCP, "http", false, "HTTP puro, sem TLS (o navegador não liberará o decodificador de vídeo)")
	flag.StringVar(&cfg.Cert, "cert", "", "certificado TLS (ex.: gerado por `tailscale cert`)")
	flag.StringVar(&cfg.Key, "key", "", "chave TLS")
	flag.StringVar(&cfg.Token, "token", "", "token de acesso (padrão: gerado e guardado em disco)")
	flag.Parse()
	if *version {
		fmt.Println("Acesso Remoto", appVersion)
		return
	}

	if _, ok := presets[cfg.Preset]; !ok {
		fatalf("qualidade inválida: %s (use low, med, high ou ultra)", cfg.Preset)
	}
	cfg.FFmpeg = resolveFFmpeg(cfg)
	dir := configDir()
	if cfg.Token == "" {
		cfg.Token = loadOrCreateToken(dir)
	}

	var inj Injector
	if !cfg.ViewOnly {
		var err error
		inj, err = NewInjector(cfg.Display)
		if err != nil {
			log.Printf("aviso: sem controle de mouse/teclado (%v) — modo somente visualização", err)
		}
	}

	srv := &Server{cfg: cfg, cap: NewCapture(cfg), inj: inj}
	mux := http.NewServeMux()
	mux.HandleFunc("/", srv.handleIndex)
	mux.HandleFunc("/ws", srv.handleWS)
	mux.HandleFunc("/thumb", srv.handleThumb)

	httpSrv := &http.Server{Addr: cfg.Addr, Handler: srv.guard(mux), ReadHeaderTimeout: 10 * time.Second}

	scheme := "https"
	if cfg.PlainTCP {
		scheme = "http"
	} else {
		certFile, keyFile := cfg.Cert, cfg.Key
		if certFile == "" {
			certFile, keyFile = ensureSelfSigned(dir)
		}
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			fatalf("não consegui carregar o certificado: %v", err)
		}
		httpSrv.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	}

	_, port, _ := net.SplitHostPort(cfg.Addr)
	var eps []endpoint
	for _, ip := range localIPs() {
		tag := "LAN"
		if isTailscale(ip) {
			tag = "Tailscale"
		}
		eps = append(eps, endpoint{tag, fmt.Sprintf("%s://%s/?t=%s", scheme, net.JoinHostPort(ip.String(), port), cfg.Token)})
	}
	sortEndpoints(eps)
	fmt.Println("\nAcesso Remoto pronto. Escaneie o QR Code com a câmera do celular ou abra o endereço:")
	for i, e := range eps {
		fmt.Printf("\n  [%s] %s\n", e.Tag, e.URL)
		if i == 0 {
			fmt.Println(qrTerminal(e.URL))
		}
	}
	if scheme == "https" && cfg.Cert == "" {
		fmt.Println("  (certificado autoassinado: aceite o aviso do navegador uma única vez)")
	}
	startQRPage(cfg.QRPort, eps, !cfg.NoOpen)
	fmt.Println()

	var err error
	if cfg.PlainTCP {
		err = httpSrv.ListenAndServe()
	} else {
		err = httpSrv.ListenAndServeTLS("", "")
	}
	fatalf("o servidor parou: %v\n(a porta %s já está em uso? feche outra cópia do programa ou use -addr :8444)", err, cfg.Addr)
}

type Server struct {
	cfg *Config
	cap *Capture
	inj Injector
}

var tailnet = mustCIDR("100.64.0.0/10")

func mustCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

func isTailscale(ip net.IP) bool {
	return tailnet.Contains(ip) || (len(ip) == 16 && ip.To4() == nil && ip.String()[:9] == "fd7a:115c")
}

// guard bloqueia IPs fora de loopback / rede privada / Tailscale.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.cfg.AllowAny {
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			ip := net.ParseIP(host)
			if ip == nil || !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || isTailscale(ip)) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authed(r *http.Request) bool {
	return subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(s.cfg.Token)) == 1
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || !s.authed(r) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(indexHTML)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize: 4096, WriteBufferSize: 64 << 10,
	CheckOrigin: func(r *http.Request) bool { return true }, // o token já protege; a origem muda conforme o IP usado
}

type inMsg struct {
	T  string  `json:"t"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	B  int     `json:"b"`
	D  bool    `json:"d"`
	DX int     `json:"dx"`
	DY int     `json:"dy"`
	K  string  `json:"k"`
	S  string  `json:"s"`
	P  string  `json:"p"`
	N  float64 `json:"n"`
	I  int     `json:"i"`
	W  float64 `json:"w"`
	H  float64 `json:"h"`
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if !s.authed(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	cl := newClient()
	mi, _ := s.cap.Current()
	hello, _ := json.Marshal(map[string]any{"t": "hello", "control": s.inj != nil, "quality": s.cap.Preset(),
		"monitors": s.cap.Monitors(), "monitor": mi})
	_ = conn.WriteMessage(websocket.TextMessage, hello)

	var wmu = make(chan struct{}, 1) // serializa escritas (vídeo + respostas de ping)
	write := func(mt int, b []byte) error {
		wmu <- struct{}{}
		defer func() { <-wmu }()
		_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		return conn.WriteMessage(mt, b)
	}

	s.cap.Add(cl)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case b := <-cl.ch:
				if write(websocket.BinaryMessage, b) != nil {
					return
				}
			case <-r.Context().Done():
				return
			}
		}
	}()
	defer s.cap.Remove(cl)

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		select {
		case <-done:
			return
		default:
		}
		var m inMsg
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch m.T {
		case "ping":
			b, _ := json.Marshal(map[string]any{"t": "pong", "n": m.N})
			_ = write(websocket.TextMessage, b)
		case "q":
			s.cap.SetPreset(m.P)
		case "mon": // escolhe qual monitor transmitir (um por vez)
			if s.cap.SetMonitor(m.I) {
				b, _ := json.Marshal(map[string]any{"t": "monitor", "monitor": m.I})
				_ = write(websocket.TextMessage, b)
			}
		case "v": // recorte para zoom nítido (coordenadas normalizadas do monitor)
			s.cap.SetRegion(Region{m.X, m.Y, m.W, m.H})
		}
		if s.inj == nil {
			continue
		}
		switch m.T {
		case "m":
			if _, mon := s.cap.Current(); mon != nil {
				s.inj.Move(mon.X+int(clamp01(m.X)*float64(mon.W-1)), mon.Y+int(clamp01(m.Y)*float64(mon.H-1)))
			}
		case "b":
			s.inj.Button(m.B, m.D)
		case "w":
			s.inj.Wheel(m.DX, m.DY)
		case "k":
			s.inj.Key(m.K, m.D)
		case "s":
			s.inj.Text(m.S)
		}
	}
}

// ---------- configuração persistente, token e certificado ----------

func configDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	d := filepath.Join(base, "tailremote")
	_ = os.MkdirAll(d, 0o700)
	return d
}

func loadOrCreateToken(dir string) string {
	p := filepath.Join(dir, "token")
	if b, err := os.ReadFile(p); err == nil && len(b) >= 16 {
		return string(b)
	}
	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	t := hex.EncodeToString(raw)
	_ = os.WriteFile(p, []byte(t), 0o600)
	return t
}

func localIPs() []net.IP {
	var out []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			out = append(out, n.IP)
		}
	}
	return out
}

func ensureSelfSigned(dir string) (string, string) {
	certP, keyP := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if _, err := os.Stat(certP); err == nil {
		return certP, keyP
	}
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "tailremote"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(10, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  append(localIPs(), net.ParseIP("127.0.0.1")),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		log.Fatal(err)
	}
	kb, _ := x509.MarshalECPrivateKey(key)
	_ = os.WriteFile(certP, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	_ = os.WriteFile(keyP, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0o600)
	return certP, keyP
}

func (s *Server) handleThumb(w http.ResponseWriter, r *http.Request) {
	if !s.authed(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	i, err := strconv.Atoi(r.URL.Query().Get("i"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	b, err := s.cap.Thumb(i)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}
