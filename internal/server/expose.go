package server

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
)

// toolDef is one tool the server can list.
type toolDef struct {
	name string
	// allow tells whether the configuration makes the tool usable, given what each machine allows; nil means always.
	allow func(*config.Config, []config.Permissions) bool
	// off follows the tool's name in the refusal of a call to it while it is not listed.
	off      string
	describe func(*config.Config) string
	add      func(*mcp.Server, *mcp.Tool)
}

const (
	noMachine = "is not allowed on any machine"

	// listTimeout limits how long unreachable machines can hold up the tool list.
	listTimeout = 3 * time.Second
)

func (t *tools) catalog() []toolDef {
	return []toolDef{
		{"machines", nil, "", fixed(machinesDescription), register(t.machines)},
		{"run", onMachines(func(p config.Permissions) bool { return p.Own.Run }), noMachine, preferring(runDescription), register(t.run)},
		{"ls", onMachines(listAccess.either), noMachine, fixed(lsDescription), register(t.ls)},
		{"get", onMachines(readAccess.either), noMachine, fixed(getDescription), register(t.get)},
		{"read", onMachines(readAccess.either), noMachine, fixed(readDescription), register(t.read)},
		{"wait", onMachines(waitAccess.either), noMachine, fixed(waitDescription), register(t.wait)},
		{"send", onMachines(inputAccess.either), noMachine, preferring(sendDescription), register(t.send)},
		{"keys", onMachines(inputAccess.either), noMachine, fixed(keysDescription), register(t.keys)},
		{"interrupt", onMachines(inputAccess.either), noMachine, fixed(interruptDescription), register(t.interrupt)},
		{"kill", onMachines(killAccess.either), noMachine, fixed(killDescription), register(t.kill)},
		{"rm", onMachines(killAccess.either), noMachine, fixed(rmDescription), register(t.rm)},
		{"exec", onMachines(func(p config.Permissions) bool { return p.Exec }), noMachine, fixed(execDescription), register(t.exec)},
		{"file_read", onMachines(func(p config.Permissions) bool { return p.FileRead }), noMachine, fixed(fileReadDescription), register(t.fileRead)},
		{"file_write", onMachines(func(p config.Permissions) bool { return p.FileWrite }), noMachine, fixed(fileWriteDescription), register(t.fileWrite)},
		{"file_edit", onMachines(func(p config.Permissions) bool { return p.FileEdit }), noMachine, fixed(fileEditDescription), register(t.fileEdit)},
		{"panel", onMachines(func(config.Permissions) bool { return true }), noMachine, fixed(panelDescription), register(t.panel)},
		{"update", func(c *config.Config, _ []config.Permissions) bool { return c.Update.Tool }, "is turned off (update.tool)", fixed(updateDescription), register(t.selfUpdate)},
	}
}

// hints tells clients which tools are safe, since some ask the user before every other call.
// A tool without hints counts as one that may destroy data, which is the protocol's default.
func hints(name string) *mcp.ToolAnnotations {
	switch name {
	case "machines", "ls", "get", "read", "wait", "file_read":
		return &mcp.ToolAnnotations{ReadOnlyHint: true}
	case "panel", "update":
		return &mcp.ToolAnnotations{DestructiveHint: new(false)}
	default:
		return nil
	}
}

// onMachines lists a tool while the permissions of some reachable machine allow it.
func onMachines(allow func(config.Permissions) bool) func(*config.Config, []config.Permissions) bool {
	return func(_ *config.Config, granted []config.Permissions) bool { return slices.ContainsFunc(granted, allow) }
}

func fixed(desc string) func(*config.Config) string {
	return func(*config.Config) string { return desc }
}

// preferring appends the run.prefer in effect, which decides how terminals are used.
func preferring(desc string) func(*config.Config) string {
	return func(c *config.Config) string {
		if c.Run.Prefer == "reuse" {
			return desc + " " + reusePreference
		}

		return desc + " " + newPreference
	}
}

// register keeps the handler's input and output types, which mcp.AddTool needs to build the schemas.
func register[In, Out any](h mcp.ToolHandlerFor[In, Out]) func(*mcp.Server, *mcp.Tool) {
	return func(s *mcp.Server, tool *mcp.Tool) { mcp.AddTool(s, tool, h) }
}

// readSettings reads the settings of every machine cfg allows, so that sync goes by them.
// sync takes a machine that fails here for one without settings; a call to it is refused all the same.
func (t *tools) readSettings(ctx context.Context, cfg *config.Config) {
	if cfg.Tools.Expose == "all" {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()

	names := slices.Clone(cfg.Machines.Allow)
	if cfg.Machines.Local {
		names = append(names, "")
	}
	if cfg.Machines.AllRemote {
		known, err := t.hc.MachineList(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "hc-mcp: tool list: %v\n", err)
		}

		for _, m := range known {
			names = append(names, m.Name)
		}
	}

	for _, r := range resolveAll(ctx, cfg, names, t.settings.Get) {
		if r.err != nil {
			fmt.Fprintf(os.Stderr, "hc-mcp: tool list: %v\n", r.err)
		}
	}
}

// granted returns what each machine cfg allows permits, as far as known. It reads nothing.
func (t *tools) granted(cfg *config.Config) []config.Permissions {
	known := t.settings.Known()

	names := slices.Clone(cfg.Machines.Allow)
	if cfg.Machines.Local {
		names = append(names, "")
	}

	var out []config.Permissions
	if cfg.Machines.AllRemote {
		out = append(out, cfg.Defaults.Permissions)
		names = slices.AppendSeq(names, maps.Keys(cfg.PerMachine))
		for m := range known {
			if m != "" {
				names = append(names, m)
			}
		}
	}

	for _, m := range names {
		o, ok := cfg.Override(m)
		if !ok {
			o = known[m]
		}

		out = append(out, cfg.Policy(o).Permissions)
	}

	return out
}

// sync lists the tools cfg allows. A listed tool is registered again only when its description changed,
// since every registration tells clients that the list changed.
func (t *tools) sync(cfg *config.Config) {
	granted := t.granted(cfg)

	t.mu.Lock()
	defer t.mu.Unlock()

	var gone []string
	for _, d := range t.defs {
		listed, ok := t.shown[d.name]
		if cfg.Tools.Expose == "all" || d.allow == nil || d.allow(cfg, granted) {
			if desc := d.describe(cfg); !ok || desc != listed {
				d.add(t.srv, &mcp.Tool{Name: t.prefix + d.name, Description: desc, Annotations: hints(d.name)})
				t.shown[d.name] = desc
			}
			continue
		}

		if ok {
			gone = append(gone, t.prefix+d.name)
			delete(t.shown, d.name)
		}
	}

	if len(gone) > 0 {
		t.srv.RemoveTools(gone...)
	}
}

// refresh brings the tool list in line with the configuration before it is read or a tool is called.
// Nothing watches the file, so a change shows on the next such request.
func (t *tools) refresh(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method != "tools/list" && method != "tools/call" {
			return next(ctx, method, req)
		}

		cfg, _ := t.store.Current()
		if cfg != nil {
			if method == "tools/list" {
				t.readSettings(ctx, cfg)
			}

			t.sync(cfg)
		}

		if call, ok := req.(*mcp.CallToolRequest); ok {
			reason, hidden := t.hidden(call.Params.Name)
			if hidden && cfg != nil {
				// A machine may have allowed the tool since its settings were last read.
				t.readSettings(ctx, cfg)
				t.sync(cfg)
				reason, hidden = t.hidden(call.Params.Name)
			}

			if hidden {
				res := &mcp.CallToolResult{}
				res.SetError(denied("%s", reason))

				return res, nil
			}
		}

		return next(ctx, method, req)
	}
}

// hidden tells why a tool of this server that the configuration keeps off the list is refused,
// since a client may still call it from a list it read earlier.
func (t *tools) hidden(name string) (string, bool) {
	base, ok := strings.CutPrefix(name, t.prefix)
	if !ok {
		return "", false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if _, listed := t.shown[base]; listed {
		return "", false
	}

	i := slices.IndexFunc(t.defs, func(d toolDef) bool { return d.name == base })
	if i < 0 {
		return "", false
	}

	return base + " " + t.defs[i].off, true
}
