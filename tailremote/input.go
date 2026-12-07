package main

// Injector envia mouse e teclado para o sistema local.
// Move recebe coordenadas absolutas em pixels do desktop virtual (o servidor converte a partir do monitor escolhido).
type Injector interface {
	Move(x, y int)
	Button(b int, down bool) // 0 esquerdo, 1 meio, 2 direito
	Wheel(dx, dy int)        // em "cliques"; dy>0 rola o conteúdo para baixo
	Key(name string, down bool)
	Text(s string)
	Close()
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Nomes de teclas seguem KeyboardEvent.key do navegador.
func fnNumber(name string) int {
	if len(name) >= 2 && name[0] == 'F' {
		n := 0
		for _, c := range name[1:] {
			if c < '0' || c > '9' {
				return 0
			}
			n = n*10 + int(c-'0')
		}
		if n >= 1 && n <= 24 {
			return n
		}
	}
	return 0
}
