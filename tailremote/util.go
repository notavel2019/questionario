package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const appVersion = "1.1.1"

// fatalf mostra o erro e, no Windows, espera Enter: quem abre o .exe com dois cliques
// não perde a mensagem quando a janela fecha sozinha.
func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "\nERRO: "+format+"\n", args...)
	if runtime.GOOS == "windows" {
		fmt.Fprint(os.Stderr, "\nPressione Enter para fechar...")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
	os.Exit(1)
}

// resolveFFmpeg procura o ffmpeg: caminho informado, PATH, ou ao lado do programa.
func resolveFFmpeg(cfg *Config) string {
	if p, err := exec.LookPath(cfg.FFmpeg); err == nil {
		return p
	}
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name = "ffmpeg.exe"
	}
	if exe, err := os.Executable(); err == nil {
		cand := filepath.Join(filepath.Dir(exe), name)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	help := "Instale o ffmpeg e rode de novo.\n  Linux: sudo apt install ffmpeg\n  macOS: brew install ffmpeg"
	if runtime.GOOS == "windows" {
		help = "O ffmpeg é o programa que captura e comprime a tela.\n  1) Abra o Prompt de Comando e rode:  winget install Gyan.FFmpeg\n  2) Feche e abra o Prompt de Comando (ou reinicie o PC) e abra este programa de novo.\n  Alternativa: coloque o arquivo ffmpeg.exe na mesma pasta deste programa."
	}
	fatalf("não encontrei o ffmpeg.\n%s", help)
	return ""
}
