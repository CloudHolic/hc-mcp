// Command hc-mcp is a stdio MCP server that relays hc (herdr-core) so that
// a model's access to other machines stays visible and controlled in herdr-app.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"
	_ "time/tzdata"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
	"github.com/CloudHolic/hc-mcp/internal/herdrapp"
	"github.com/CloudHolic/hc-mcp/internal/server"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "", "configuration file (default ~/.config/hc-mcp/config.json)")
	hcPath := flag.String("hc", "hc", "path to the hc executable")
	flag.Parse()

	home, err := herdrapp.Home()
	if err != nil {
		return err
	}

	installed, err := herdrapp.Installed(home)
	if err != nil {
		return err
	}
	if !installed {
		return fmt.Errorf("herdr-app is not installed (looked for %s)", home)
	}

	bin, err := exec.LookPath(*hcPath)
	if err != nil {
		return fmt.Errorf("hc not found(%v); pass its path with --hc", err)
	}

	path, err := config.DefaultPath()
	if err != nil {
		return err
	}

	// The guard recognizes this directory by identity, which needs it to exist.
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	explicit := *configPath != ""
	if explicit {
		if path, err = filepath.Abs(*configPath); err != nil {
			return err
		}
	}

	store, err := config.Open(path, explicit)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := hc.New(bin)
	helloCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	_, err = client.Hello(helloCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("cannot reach hc: %w", err)
	}

	srv, err := server.New(store, client, config.Guard{Dir: dir, File: path}, version)
	if err != nil {
		return err
	}
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}
