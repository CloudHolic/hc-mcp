//go:build !windows

package hc

import "os/exec"

func configure(*exec.Cmd) {}
