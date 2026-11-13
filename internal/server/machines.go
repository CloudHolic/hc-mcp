package server

import (
	"context"
	"maps"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
)

const machinesDescription = "List the machines this server may reach and what is allowed on each. Call it before other tools."

type machinesResult struct {
	Prefer            string         `json:"prefer" jsonschema:"start a new terminal per command (new) or reuse an existing one (reuse)"`
	AllowWithoutSpace bool           `json:"allow_without_space" jsonschema:"whether run may start terminals that herdr-app does not show"`
	Warning           string         `json:"warning,omitempty" jsonschema:"set when the configuration file is broken and the last good one is in use"`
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
	cfg, warn := t.store.Current()
	if cfg == nil {
		return nil, machinesResult{}, warn
	}

	out := machinesResult{
		Prefer:            cfg.Run.Prefer,
		AllowWithoutSpace: cfg.AllowWithoutSpace,
		Machines:          []machineEntry{},
	}
	if warn != nil {
		out.Warning = warn.Error()
	}

	if p := cfg.Policy(""); p.Allowed {
		out.Machines = append(out.Machines, entry("", true, "local", p))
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
		out.Machines = append(out.Machines, entry(name, false, states[name], cfg.Policy(name)))
	}

	return nil, out, nil
}

func entry(name string, local bool, state string, p config.Policy) machineEntry {
	return machineEntry{
		Name:               name,
		Local:              local,
		State:              state,
		Visible:            p.SpaceID != "",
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
