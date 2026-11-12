// Command hc-mcp is a stdio MCP server that relays hc (herdr-core) so that
// a model's access to other machines stays visible and controlled in herdr-app.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/herdrapp"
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

	path, explicit := *configPath, *configPath != ""
	if !explicit {
		if path, err = config.DefaultPath(); err != nil {
			return err
		}
	}
	if _, err := config.Open(path, explicit); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	server := mcp.NewServer(
		&mcp.Implementation{Name: "hc-mcp", Version: version},
		&mcp.ServerOptions{HasTools: true},
	)
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}
