package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
	"github.com/CloudHolic/hc-mcp/internal/settings"
)

const settingsTimeout = 10 * time.Second

// settingsOutput is read by herdr-app mods.
type settingsOutput struct {
	Version  uint64          `json:"version"`
	Settings json.RawMessage `json:"settings"`
	Error    string          `json:"error,omitempty"` // why hc-mcp refuses these settings
}

// runSettings prints the settings that a machine keeps for itself, or replaces them with --set.
func runSettings(args []string) error {
	fs := flag.NewFlagSet("settings", flag.ExitOnError)
	machine := fs.String("machine", "", "the machine whose settings to use; empty for the local machine (required)")
	set := fs.String("set", "", "replace the settings with this JSON object; null removes them")
	version := fs.Uint64("version", 0, "the version that --set replaces, as last printed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("settings takes no arguments, got %q", fs.Args())
	}

	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if !given["machine"] {
		return errors.New("--machine is required; leave its value empty for the local machine")
	}
	if given["set"] != given["version"] {
		return errors.New("--set and --version must be used together")
	}

	path, err := config.DefaultPath()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c, err := connect(ctx, "hc", false)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, settingsTimeout)
	defer cancel()

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)

	if given["set"] {
		v, err := settings.Write(ctx, c.client, *machine, json.RawMessage(*set), *version)
		if e, ok := errors.AsType[*hc.Error](err); ok && e.Kind == "conflict" {
			return fmt.Errorf("the settings of machine %q are no longer at version %d; read them again", *machine, *version)
		}
		if err != nil {
			return fmt.Errorf("settings of machine %q not written: %w", *machine, err)
		}

		// The settings are written by now; without the mark, servers only notice them later.
		if err := settings.MarkChanged(filepath.Dir(path)); err != nil {
			fmt.Fprintln(os.Stderr, "hc-mcp: running servers may take 30 seconds to follow the new settings:", err)
		}

		return enc.Encode(struct {
			Version uint64 `json:"version"`
		}{v})
	}

	data, v, err := c.client.DocGet(ctx, *machine, settings.Doc)
	if err != nil {
		return fmt.Errorf("settings of machine %q not read: %w", *machine, err)
	}

	out := settingsOutput{Version: v, Settings: data}
	if _, err := config.ParseOverride(data); err != nil {
		out.Error = err.Error()
	}

	return enc.Encode(out)
}
