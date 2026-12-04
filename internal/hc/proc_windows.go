//go:build windows

package hc

import (
	"os"
	"os/exec"
	"syscall"
)

// createNoWindow keeps hc.exe from opening a console window when hc-mcp runs without one,
// as it does under a desktop MCP client.
const createNoWindow = 0x08000000

func configure(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	// wsl.exe prints its own errors in UTF-16LE unless WSL_UTF8=1 is set.
	if cmd.Env == nil {
		cmd.Env = append(os.Environ(), "WSL_UTF8=1")
	}
}
