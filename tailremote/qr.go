package main

import (
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/skip2/go-qrcode"
)

// endpoint é um endereço pelo qual o celular pode acessar o agente.
type endpoint struct {
	Tag string // "Tailscale" ou "LAN"
	URL string
}

// sortEndpoints coloca o Tailscale primeiro.
func sortEndpoints(eps []endpoint) {
	sort.SliceStable(eps, func(i, j int) bool { return eps[i].Tag == "Tailscale" && eps[j].Tag != "Tailscale" })
}

// qrTerminal desenha o QR com meio-blocos Unicode (2 linhas por caractere).
// Módulos claros viram blocos cheios, para terminais de fundo escuro.
func qrTerminal(s string) string {
	q, err := qrcode.New(s, qrcode.Low)
	if err != nil {
		return ""
	}
	bm := q.Bitmap() // true = módulo escuro; já inclui a borda
	var b strings.Builder
	for y := 0; y < len(bm); y += 2 {
		b.WriteString("  ")
		for x := range bm[y] {
			top := !bm[y][x]
			bottom := true
			if y+1 < len(bm) {
				bottom = !bm[y+1][x]
			}
			switch {
			case top && bottom:
				b.WriteString("█")
			case top:
				b.WriteString("▀")
			case bottom:
				b.WriteString("▄")
			default:
				b.WriteString(" ")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// startQRPage serve uma página SÓ em localhost com o QR de cada endereço
// e a abre no navegador do PC. Ela contém o token, por isso nunca escuta na rede.
func startQRPage(port string, eps []endpoint, open bool) {
	if len(eps) == 0 {
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/qr.png", func(w http.ResponseWriter, r *http.Request) {
		i, err := strconv.Atoi(r.URL.Query().Get("i"))
		if err != nil || i < 0 || i >= len(eps) {
			http.NotFound(w, r)
			return
		}
		png, err := qrcode.Encode(eps[i].URL, qrcode.Medium, 360)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(png)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var cards strings.Builder
		for i, e := range eps {
			hint := "Rede Wi-Fi local (celular e PC na mesma rede)"
			if e.Tag == "Tailscale" {
				hint = "De qualquer lugar (Tailscale ligado no celular)"
			}
			fmt.Fprintf(&cards, `<div class="c"><h2>%s</h2><p>%s</p><img src="/qr.png?i=%d" width="260" height="260" alt="QR"><code>%s</code></div>`,
				html.EscapeString(e.Tag), hint, i, html.EscapeString(e.URL))
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, `<!doctype html><meta charset=utf-8><title>Acesso Remoto — QR Code</title>
<style>body{font:16px system-ui,sans-serif;background:#fff;color:#0f172a;margin:0;padding:32px;text-align:center}
h1{margin:0 0 6px}.s{color:#5b6475;margin:0 0 28px}.g{display:flex;gap:24px;justify-content:center;flex-wrap:wrap}
.c{border:1px solid #e6e9ef;border-radius:18px;padding:22px;max-width:340px}.c h2{margin:0}.c p{color:#5b6475;margin:4px 0 12px}
code{display:block;word-break:break-all;font-size:12px;background:#f5f7fb;padding:8px;border-radius:8px;margin-top:10px;user-select:all}</style>
<h1>Escaneie com a câmera do celular</h1><p class=s>Abra o link que aparecer. Na primeira vez, aceite o aviso do certificado.</p>
<div class=g>%s</div>`, cards.String())
	})
	addr := net.JoinHostPort("127.0.0.1", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("página de QR indisponível (%v)", err)
		return
	}
	go http.Serve(ln, mux)
	u := "http://" + addr + "/"
	fmt.Printf("  Página com QR Code (só neste PC): %s\n", u)
	if open {
		openBrowser(u)
	}
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
