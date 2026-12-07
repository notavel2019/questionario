//go:build !linux && !windows

package main

import "errors"

// Controle de mouse/teclado ainda não implementado nesta plataforma
// (a tela é transmitida normalmente, somente em modo visualização).
func NewInjector(display string) (Injector, error) {
	return nil, errors.New("entrada de mouse/teclado não suportada neste sistema operacional")
}
