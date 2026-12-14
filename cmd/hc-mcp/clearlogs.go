package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const clearTimeout = 10 * time.Second

// runClearLogs removes one entry, one machine's entries, or the whole activity log. It clears what it can
// reach and returns the rest as an error, so one unreachable machine never keeps the others from being cleared.
func runClearLogs(args []string) error {
	fs := flag.NewFlagSet("clear-logs", flag.ExitOnError)
	all := fs.Bool("all", false, "clear the entries of every allowed machine as well as this computer's log")
	var id, machine *string
	fs.Func("id", "remove only the entry with this id, from this computer and from --machine", func(v string) error {
		if v == "" {
			return errors.New("must not be empty")
		}

		id = &v
		return nil
	})
	fs.Func("machine", "remove only this machine's entries; empty for the local machine", func(v string) error {
		machine = &v
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("clear-logs takes no arguments, got %q", fs.Args())
	}
	if *all && (id != nil || machine != nil) {
		return errors.New("--all cannot be combined with --id or --machine")
	}

	path, err := config.DefaultPath()
	if err != nil {
		return err
	}

	// The files go first: removing them needs neither hc nor a valid configuration.
	var errs []error
	if id == nil && machine == nil {
		n, err := activity.Clear(filepath.Join(filepath.Dir(path), activity.DirName))
		fmt.Printf("removed %d log files\n", n)
		errs = append(errs, err)
	}

	store, err := config.Open(path, false)
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	cfg := store.LastGood()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c, err := connect(ctx, "hc", false)
	if err != nil {
		return errors.Join(append(errs, err)...)
	}

	// What to remove from each core, by machine.
	targets := map[string]func(activity.Entry) bool{}
	switch {
	case id != nil:
		match := func(e activity.Entry) bool { return e.ID == *id }
		targets[""] = match
		if machine != nil {
			targets[*machine] = match
		}
	case machine != nil:
		targets[*machine] = concerns("")
		targets[""] = concerns(*machine)
	default:
		targets[""] = func(activity.Entry) bool { return true }
		if *all {
			machines, err := logMachines(ctx, c.client, cfg)
			errs = append(errs, err)
			for _, m := range machines {
				targets[m] = concerns("")
			}
		}
	}

	log := activity.New(c.client)
	removed := 0

	var mu sync.Mutex
	var wg sync.WaitGroup
	for on, match := range targets {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, clearTimeout)
			defer cancel()

			n, err := log.Remove(ctx, cfg.Log.Doc, on, match)

			mu.Lock()
			defer mu.Unlock()

			removed += n
			if e, ok := errors.AsType[*hc.Error](err); ok && e.Kind == "machine_unknown" {
				// A machine taken out of hc has no log left to clear, only what this computer kept about it.
				fmt.Fprintf(os.Stderr, "hc-mcp: hc does not know machine %q; looked only on this computer\n", on)
				return
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("log of machine %q not cleared: %w", on, err))
			}
		})
	}
	wg.Wait()

	fmt.Printf("removed %d entries\n", removed)
	return errors.Join(errs...)
}

// concerns matches the entries about machine, as the core that keeps them names it.
func concerns(machine string) func(activity.Entry) bool {
	return func(e activity.Entry) bool {
		return e.Machine != nil && *e.Machine == machine
	}
}
