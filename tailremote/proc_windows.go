//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hideConsole evita que o ffmpeg abra uma janela de console extra.
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
