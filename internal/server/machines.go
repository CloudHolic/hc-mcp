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
	SettingsError      string             `json:"settings_error,omitempty" jsonschema:"why nothing is allowed on this machine: its settings cannot be read, or are invalid"`
	SettingsInConfig   bool               `json:"settings_in_config,omitempty" jsonschema:"config.json on this computer still decides for this machine, not the settings the machine keeps; the user can move them in herdr-app"`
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

	states := make(map[string]string)
	if cfg.Reaches("") {
		states[""] = "local"
	}
	for _, name := range cfg.Machines.Allow {
		states[name] = "not added"
	}

	if cfg.Machines.AllRemote || len(cfg.Machines.Allow) > 0 {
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

	names := slices.Sorted(maps.Keys(states))
	policies := resolveAll(ctx, cfg, names, t.settings.Fresh)
	for _, name := range names {
		e := entry(name, states[name], visible(name), policies[name])
		_, e.SettingsInConfig = cfg.Override(name)
		out.Machines = append(out.Machines, e)
	}

	// What was just read may allow a tool that is not listed yet.
	t.sync(cfg)

	return nil, out, nil
}

func entry(name, state string, visible bool, p resolved) machineEntry {
	e := machineEntry{
		Name:               name,
		Local:              name == "",
		State:              state,
		Visible:            visible,
		Permissions:        p.Permissions,
		DenyPaths:          nonNil(p.DenyPaths),
		CwdRoots:           nonNil(p.CwdRoots),
		CwdRootsEmpty:      p.CwdRootsEmpty,
		ExecTimeoutSeconds: p.ExecTimeoutSeconds,
	}
	if p.err != nil {
		e.SettingsError = p.err.Error()
	}

	return e
}

// nonNil keeps a list that a file set to null from reaching the client as null,
// which the output schema would reject.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}

	return s
}
