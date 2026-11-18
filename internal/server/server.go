// Package server builds the MCP server and registers its tools.
package server

import (
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

type tools struct {
	store *config.Store
	guard config.Guard
	hc    *hc.Client
	log   *activity.Log
}

// New builds the server. Tool names take the tools.prefix in effect at startup.
func New(store *config.Store, client *hc.Client, guard config.Guard, version string) (*mcp.Server, error) {
	cfg, err := store.Current()
	if err != nil {
		return nil, err
	}

	s := mcp.NewServer(&mcp.Implementation{Name: "hc-mcp", Version: version}, nil)
	t := &tools{
		store: store,
		guard: guard,
		hc:    client,
		// Inside the guarded folder, so file tools can neither read nor rewrite the record.
		log: activity.New(client, filepath.Join(guard.Dir, "logs")),
	}
	s.AddReceivingMiddleware(t.logCalls)
	p := cfg.Tools.Prefix

	mcp.AddTool(s, &mcp.Tool{Name: p + "machines", Description: machinesDescription}, t.machines)
	mcp.AddTool(s, &mcp.Tool{Name: p + "run", Description: runDescription}, t.run)
	mcp.AddTool(s, &mcp.Tool{Name: p + "ls", Description: lsDescription}, t.ls)
	mcp.AddTool(s, &mcp.Tool{Name: p + "get", Description: getDescription}, t.get)
	mcp.AddTool(s, &mcp.Tool{Name: p + "read", Description: readDescription}, t.read)
	mcp.AddTool(s, &mcp.Tool{Name: p + "wait", Description: waitDescription}, t.wait)
	mcp.AddTool(s, &mcp.Tool{Name: p + "send", Description: sendDescription}, t.send)
	mcp.AddTool(s, &mcp.Tool{Name: p + "keys", Description: keysDescription}, t.keys)
	mcp.AddTool(s, &mcp.Tool{Name: p + "interrupt", Description: interruptDescription}, t.interrupt)
	mcp.AddTool(s, &mcp.Tool{Name: p + "kill", Description: killDescription}, t.kill)
	mcp.AddTool(s, &mcp.Tool{Name: p + "rm", Description: rmDescription}, t.rm)
	mcp.AddTool(s, &mcp.Tool{Name: p + "exec", Description: execDescription}, t.exec)
	mcp.AddTool(s, &mcp.Tool{Name: p + "file_read", Description: fileReadDescription}, t.fileRead)
	mcp.AddTool(s, &mcp.Tool{Name: p + "file_write", Description: fileWriteDescription}, t.fileWrite)
	mcp.AddTool(s, &mcp.Tool{Name: p + "file_edit", Description: fileEditDescription}, t.fileEdit)

	return s, nil
}
