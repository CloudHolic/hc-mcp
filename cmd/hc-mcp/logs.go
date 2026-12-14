package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"sync"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const readTimeout = 5 * time.Second

// logsOutput is read by herdr-app mods.
type logsOutput struct {
	Entries []activity.Entry  `json:"entries"`
	More    bool              `json:"more"`
	Errors  map[string]string `json:"errors"` // by machine; "" is this computer
}

// runLogs prints the activity log of this computer and its machines as one JSON object.
// A machine that cannot be read is reported in it instead of failing the rest.
func runLogs(args []string) error {
	fs := flag.NewFlagSet("logs", flag.ExitOnError)
	limit := fs.Int("limit", 200, "print at most this many entries")
	var machine *string
	fs.Func("machine", "print only this machine's entries; empty for the local machine (default every allowed machine)", func(v string) error {
		machine = &v
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("logs takes no arguments, got %q", fs.Args())
	}
	if *limit < 1 {
		return fmt.Errorf("--limit must be at least 1, got %d", *limit)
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

	out := logsOutput{Errors: map[string]string{}}
	problem := func(machine string, err error) {
		if prev := out.Errors[machine]; prev != "" {
			out.Errors[machine] = prev + "; " + err.Error()
			return
		}

		out.Errors[machine] = err.Error()
	}

	cfg := config.Default()
	if store, err := config.Open(path, false); err != nil {
		problem("", err)
	} else {
		cfg = store.LastGood()
	}

	var machines []string
	switch {
	case machine == nil:
		if machines, err = logMachines(ctx, c.client, cfg); err != nil {
			problem("", err)
		}
	case *machine != "":
		machines = []string{*machine}
	}

	log := activity.New(c.client)
	sources := append([]string{""}, machines...)
	lists := make([][]activity.Entry, len(sources))

	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, on := range sources {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, readTimeout)
			defer cancel()

			entries, skipped, err := log.Read(ctx, cfg.Log.Doc, on)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				problem(on, err)
			}
			if skipped > 0 {
				fmt.Fprintf(os.Stderr, "hc-mcp: skipped %d malformed log entries of machine %q\n", skipped, on)
			}

			lists[i] = entries
		})
	}
	wg.Wait()

	if machine != nil {
		lists[0] = slices.DeleteFunc(lists[0], func(e activity.Entry) bool {
			return e.Machine == nil || *e.Machine != *machine
		})
	}

	out.Entries, out.More = activity.Merge(*limit, lists...)

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}

// logMachines returns the remote machines whose logs belong to the log of this computer.
func logMachines(ctx context.Context, client *hc.Client, cfg *config.Config) ([]string, error) {
	if !cfg.Machines.AllRemote {
		return cfg.Machines.Allow, nil
	}

	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	machines, err := client.MachineList(ctx)
	if err != nil {
		return nil, err
	}

	names := make([]string, len(machines))
	for i, m := range machines {
		names[i] = m.Name
	}

	return names, nil
}
