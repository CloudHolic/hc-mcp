package server

import (
	"context"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
)

// toolDef is one tool the server can list.
type toolDef struct {
	name string
	// allow tells whether a machine's permissions make the tool usable there; nil means always.
	allow    func(config.Permissions) bool
	describe func(*config.Config) string
	add      func(*mcp.Server, *mcp.Tool)
}

func (t *tools) catalog() []toolDef {
	return []toolDef{
		{"machines", nil, fixed(machinesDescription), register(t.machines)},
		{"run", func(p config.Permissions) bool { return p.Own.Run }, preferring(runDescription), register(t.run)},
		{"ls", listAccess.either, fixed(lsDescription), register(t.ls)},
		{"get", readAccess.either, fixed(getDescription), register(t.get)},
		{"read", readAccess.either, fixed(readDescription), register(t.read)},
		{"wait", waitAccess.either, fixed(waitDescription), register(t.wait)},
		{"send", inputAccess.either, preferring(sendDescription), register(t.send)},
		{"keys", inputAccess.either, fixed(keysDescription), register(t.keys)},
		{"interrupt", inputAccess.either, fixed(interruptDescription), register(t.interrupt)},
		{"kill", killAccess.either, fixed(killDescription), register(t.kill)},
		{"rm", killAccess.either, fixed(rmDescription), register(t.rm)},
		{"exec", func(p config.Permissions) bool { return p.Exec }, fixed(execDescription), register(t.exec)},
		{"file_read", func(p config.Permissions) bool { return p.FileRead }, fixed(fileReadDescription), register(t.fileRead)},
		{"file_write", func(p config.Permissions) bool { return p.FileWrite }, fixed(fileWriteDescription), register(t.fileWrite)},
		{"file_edit", func(p config.Permissions) bool { return p.FileEdit }, fixed(fileEditDescription), register(t.fileEdit)},
	}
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

// sync lists the tools cfg allows. A listed tool is registered again only when its description changed,
// since every registration tells clients that the list changed.
func (t *tools) sync(cfg *config.Config) {
	t.mu.Lock()
	defer t.mu.Unlock()

	var gone []string
	for _, d := range t.defs {
		listed, ok := t.shown[d.name]
		if cfg.Tools.Expose == "all" || d.allow == nil || cfg.Allows(d.allow) {
			if desc := d.describe(cfg); !ok || desc != listed {
				d.add(t.srv, &mcp.Tool{Name: t.prefix + d.name, Description: desc})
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

		if cfg, _ := t.store.Current(); cfg != nil {
			t.sync(cfg)
		}

		if call, ok := req.(*mcp.CallToolRequest); ok {
			if name, hidden := t.hidden(call.Params.Name); hidden {
				res := &mcp.CallToolResult{}
				res.SetError(denied("%s is not allowed on any machine", name))

				return res, nil
			}
		}

		return next(ctx, method, req)
	}
}

// hidden reports a tool of this server that the configuration keeps off the list,
// which a client may still call from a list it read earlier.
func (t *tools) hidden(name string) (string, bool) {
	base, ok := strings.CutPrefix(name, t.prefix)
	if !ok {
		return "", false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	_, listed := t.shown[base]
	return base, !listed && slices.ContainsFunc(t.defs, func(d toolDef) bool { return d.name == base })
}
