//go:build windows

package herdrapp

import (
	"os/exec"
	"syscall"
)

// createNoWindow keeps herdr-app from opening a console window when hc-mcp runs without one,
// as it does under a desktop MCP client.
const createNoWindow = 0x08000000

func configure(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
