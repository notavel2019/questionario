package main

import (
	"fmt"
	"sort"
)

// Monitor é uma tela física, em pixels do desktop virtual (X/Y podem ser negativos no Windows).
type Monitor struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	W       int    `json:"w"`
	H       int    `json:"h"`
	Primary bool   `json:"primary"`
	Label   string `json:"label"` // texto para o celular: "Tela 1 · Principal · 1920×1080 · à esquerda"
}

// finalizeMonitors ordena da esquerda para a direita (depois de cima para baixo),
// numera a partir de 1 e monta o texto de identificação de cada tela.
func finalizeMonitors(ms []Monitor) []Monitor {
	ms = dropSpanning(ms)
	sort.SliceStable(ms, func(i, j int) bool {
		if ms[i].X != ms[j].X {
			return ms[i].X < ms[j].X
		}
		return ms[i].Y < ms[j].Y
	})
	minX, maxX := 1<<30, -(1 << 30)
	for _, m := range ms {
		if m.X < minX {
			minX = m.X
		}
		if m.X > maxX {
			maxX = m.X
		}
	}
	for i := range ms {
		ms[i].ID = i
		pos := ""
		if len(ms) > 1 {
			switch {
			case ms[i].X == minX && maxX != minX:
				pos = " · à esquerda"
			case ms[i].X == maxX && maxX != minX:
				pos = " · à direita"
			case maxX != minX:
				pos = " · no meio"
			default:
				pos = fmt.Sprintf(" · posição %d", i+1)
			}
		}
		main := ""
		if ms[i].Primary {
			main = " · Principal"
		}
		ms[i].Label = fmt.Sprintf("Tela %d%s · %d×%d%s", i+1, main, ms[i].W, ms[i].H, pos)
	}
	return ms
}

// defaultMonitor devolve o índice da tela principal (ou 0).
func defaultMonitor(ms []Monitor) int {
	for i, m := range ms {
		if m.Primary {
			return i
		}
	}
	return 0
}

// dropSpanning remove monitores que apenas englobam outros dois ou mais
// (por exemplo, um monitor "virtual" que cobre o desktop inteiro), para não listar telas fantasmas.
func dropSpanning(ms []Monitor) []Monitor {
	inside := func(a, b Monitor) bool { // b dentro de a, e menor
		return b.X >= a.X && b.Y >= a.Y && b.X+b.W <= a.X+a.W && b.Y+b.H <= a.Y+a.H && b.W*b.H < a.W*a.H
	}
	var out []Monitor
	for i, a := range ms {
		n := 0
		for j, b := range ms {
			if i != j && inside(a, b) {
				n++
			}
		}
		if n < 2 {
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		return ms
	}
	return out
}
