package main

import (
	"flag"
	"fmt"
	"path/filepath"

	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
)

func runClearLogs(args []string) error {
	fs := flag.NewFlagSet("clear-logs", flag.ExitOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("clear-logs takes no arguments, got %q", fs.Args())
	}

	path, err := config.DefaultPath()
	if err != nil {
		return err
	}

	n, err := activity.Clear(filepath.Join(filepath.Dir(path), activity.DirName))
	fmt.Printf("removed %d log files\n", n)
	return err
}
