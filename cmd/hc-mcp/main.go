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
	"path/filepath"
	"runtime/debug"
	_ "time/tzdata"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/herdrapp"
	"github.com/CloudHolic/hc-mcp/internal/server"
	"github.com/CloudHolic/hc-mcp/internal/space"
	"github.com/CloudHolic/hc-mcp/internal/update"
)

var version = "dev"

func main() {
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	var err error
	switch cmd {
	case "update":
		err = runUpdate(os.Args[2:])
	case "logs":
		err = runLogs(os.Args[2:])
	case "clear-logs":
		err = runClearLogs(os.Args[2:])
	case "settings":
		err = runSettings(os.Args[2:])
	default:
		err = run()
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "", "configuration file (default ~/.config/hc-mcp/config.json)")
	hcPath := flag.String("hc", "hc", "path to the hc executable")
	flag.Parse()

	hcExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "hc" {
			hcExplicit = true
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c, err := connect(ctx, *hcPath, hcExplicit)
	if err != nil {
		return err
	}

	exe, err := executable()
	if err != nil {
		return err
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

	v, module := buildVersion()
	upd := update.New(exe, v, module, dir)
	if err := update.Cleanup(exe); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp:", err)
	}

	if err := writeModPrompt(dir); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp: MOD_PROMPT.md:", err)
	}
	if err := writeLocales(dir); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp: locales:", err)
	}
	if err := writeExecutable(dir, exe); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp: executable:", err)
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

	helloCtx, cancel := context.WithTimeout(ctx, c.helloTimeout)
	_, err = c.client.Hello(helloCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("cannot reach hc: %w", err)
	}

	app, err := herdrapp.LookApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp: herdr-app not found on PATH; run uses only spaces made earlier:", err)
	}

	spaces := space.NewManager(dir, c.home, app, c.client)
	guard := config.Guard{Dir: dir, File: path, Exe: exe, Resolve: c.resolve}
	srv, err := server.New(store, c.client, guard, spaces, upd)
	if err != nil {
		return err
	}

	if cfg, _ := store.Current(); cfg != nil && cfg.Update.Check {
		go func() {
			if err := upd.Refresh(ctx); err != nil {
				fmt.Fprintln(os.Stderr, "hc-mcp: update check:", err)
			}
		}()
	}

	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}

// executable returns the real file behind this process, which package managers often start through a link.
func executable() (string, error) {
	p, err := os.Executable()
	if err == nil {
		p, err = filepath.EvalSymlinks(p)
	}
	if err != nil {
		return "", fmt.Errorf("cannot find this executable: %w", err)
	}

	return p, nil
}

// buildVersion falls back to the module version, which go install records instead of setting version.
func buildVersion() (string, bool) {
	if version != "dev" {
		return version, false
	}

	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return version, false
	}

	return info.Main.Version, true
}
