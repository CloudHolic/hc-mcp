package server

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
)

type machinesResult struct {
	notice
	Version           string         `json:"version" jsonschema:"the hc-mcp version running now"`
	Latest            string         `json:"latest,omitempty" jsonschema:"the newest hc-mcp release, when known"`
	HowToUpdate       string         `json:"how_to_update,omitempty" jsonschema:"set when a newer release exists: the command to run, or what to install"`
	Prefer            string         `json:"prefer" jsonschema:"start a new terminal per command (new) or reuse an existing one (reuse)"`
	AllowWithoutSpace bool           `json:"allow_without_space" jsonschema:"whether run may start terminals that herdr-app does not show"`
	Machines          []machineEntry `json:"machines" jsonschema:"the machines that may be reached, local first"`
}

type machineEntry struct {
	Name               string             `json:"name" jsonschema:"pass to other tools; empty for the local machine"`
	Local              bool               `json:"local" jsonschema:"the machine hc-mcp runs on"`
	State              string             `json:"state" jsonschema:"hc connection state, local, or not added"`
	Visible            bool               `json:"visible" jsonschema:"terminals started here appear in herdr-app"`
	Permissions        config.Permissions `json:"permissions" jsonschema:"what is allowed on this machine"`
	DenyPaths          []string           `json:"deny_paths" jsonschema:"file patterns the file tools refuse"`
	CwdRoots           []string           `json:"cwd_roots" jsonschema:"directories a working directory must be under"`
	CwdRootsEmpty      string             `json:"cwd_roots_empty" jsonschema:"when cwd_roots is empty: allow any directory, or deny"`
	ExecTimeoutSeconds int                `json:"exec_timeout_seconds" jsonschema:"time limit of exec in seconds"`
}

func (t *tools) machines(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, machinesResult, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, machinesResult{}, err
	}

	out := machinesResult{
		notice:            n,
		Version:           t.updates.Version(),
		Prefer:            cfg.Run.Prefer,
		AllowWithoutSpace: cfg.AllowWithoutSpace,
		Machines:          []machineEntry{},
	}

	// With checks turned off, an old answer would only grow staler.
	if cfg.Update.Check {
		s, err := t.updates.Known()
		if err != nil {
			fmt.Fprintf(os.Stderr, "hc-mcp: update cache: %v\n", err)
		}

		out.Latest, out.HowToUpdate = s.Latest, s.HowTo
	}

	visible, err := t.spaces.Visible(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hc-mcp: herdr-app spaces: %v\n", err)
		out.add("herdr-app spaces: " + err.Error())
		visible = func(string) bool { return false }
	}

	if p := cfg.Policy(""); p.Allowed {
		out.Machines = append(out.Machines, entry("", true, "local", p, visible("")))
	}

	states := make(map[string]string)
	for _, name := range cfg.Machines.Allow {
		states[name] = "not added"
	}

	if cfg.Machines.AllRemote || len(states) > 0 {
		known, err := t.hc.MachineList(ctx)
		if err != nil {
			return nil, machinesResult{}, err
		}

		for _, m := range known {
			if _, listed := states[m.Name]; listed || cfg.Machines.AllRemote {
				states[m.Name] = m.State
			}
		}
	}

	for _, name := range slices.Sorted(maps.Keys(states)) {
		out.Machines = append(out.Machines, entry(name, false, states[name], cfg.Policy(name), visible(name)))
	}

	return nil, out, nil
}

func entry(name string, local bool, state string, p config.Policy, visible bool) machineEntry {
	return machineEntry{
		Name:               name,
		Local:              local,
		State:              state,
		Visible:            visible,
		Permissions:        p.Permissions,
		DenyPaths:          nonNil(p.DenyPaths),
		CwdRoots:           nonNil(p.CwdRoots),
		CwdRootsEmpty:      p.CwdRootsEmpty,
		ExecTimeoutSeconds: p.ExecTimeoutSeconds,
	}
}

// nonNil keeps a list that a file set to null from reaching the client as null,
// which the output schema would reject.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}

	return s
}
