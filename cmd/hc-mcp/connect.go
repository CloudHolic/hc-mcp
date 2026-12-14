package main

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/hc"
	"github.com/CloudHolic/hc-mcp/internal/herdrapp"
)

// core is the herdr-core that herdr-app uses on this computer.
type core struct {
	client       *hc.Client
	helloTimeout time.Duration

	// home and resolve are set only for a core inside WSL, whose paths differ from this process's.
	home    string
	resolve func(context.Context, string) (string, error)
}

// connect finds that core. hcPath names the hc executable; explicit tells that the user chose it,
// which then wins over herdr-app's own setting.
func connect(ctx context.Context, hcPath string, explicit bool) (core, error) {
	home, err := herdrapp.Home()
	if err != nil {
		return core{}, err
	}

	installed, err := herdrapp.Installed(home)
	if err != nil {
		return core{}, err
	}
	if !installed {
		return core{}, fmt.Errorf("herdr-app is not installed (looked for %s)", home)
	}

	settings, err := herdrapp.ReadSettings(home)
	if err != nil {
		return core{}, err
	}

	if settings.WSL == "" {
		bin, err := exec.LookPath(hcPath)
		if err != nil {
			return core{}, fmt.Errorf("hc not found (%w); put it on PATH, or start the server with --hc", err)
		}

		return core{client: hc.New(bin), helloTimeout: 5 * time.Second}, nil
	}

	if !explicit && settings.Core != "" {
		hcPath = settings.Core
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	wsl, err := hc.ResolveWSL(ctx, settings.WSL, hcPath)
	if err != nil {
		return core{}, err
	}

	return core{
		client:       wsl.Client(),
		helloTimeout: 10 * time.Second,
		home:         wsl.Home,
		resolve:      wsl.WindowsPath,
	}, nil
}
