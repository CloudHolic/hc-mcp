package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/update"
)

// runUpdate needs neither herdr-app nor hc, so that an installation they no longer work with can still be updated.
func runUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	check := fs.Bool("check", false, "only report whether a newer release exists")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("update takes no arguments, got %q", fs.Args())
	}

	exe, err := executable()
	if err != nil {
		return err
	}

	path, err := config.DefaultPath()
	if err != nil {
		return err
	}

	v, module := buildVersion()
	upd := update.New(exe, v, module, filepath.Dir(path))
	if err := update.Cleanup(exe); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp:", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Printf("hc-mcp %s, installed by %s\n", upd.Version(), upd.Method())

	var r update.Result
	if *check {
		r.Status, err = upd.Check(ctx)
	} else {
		r, err = upd.Apply(ctx)
	}
	if err != nil {
		return err
	}

	switch {
	case r.Latest == "":
		fmt.Println("no release found")
	case r.Replaced:
		fmt.Printf("replaced with %s; restart the clients that run hc-mcp to use it\n", r.Latest)
	case r.Newer:
		fmt.Printf("%s is available; to update: %s\n", r.Latest, r.HowTo)
	default:
		fmt.Printf("latest release: %s; nothing to update\n", r.Latest)
	}

	return nil
}
