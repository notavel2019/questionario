//go:build !linux && !windows

package main

// Sem enumeração nesta plataforma: usa a captura padrão (tela inteira / dispositivo configurado).
func ListMonitors(display string) []Monitor { return nil }
