//go:build !windows

package herdrapp

import "os/exec"

func configure(*exec.Cmd) {}
