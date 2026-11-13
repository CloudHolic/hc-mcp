// Package server builds the MCP server and registers its tools.
package server

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

type tools struct {
	store *config.Store
	hc    *hc.Client
}

// New builds the server. Tool names take the tools.prefix in effect at startup.
func New(store *config.Store, client *hc.Client, version string) (*mcp.Server, error) {
	cfg, err := store.Current()
	if err != nil {
		return nil, err
	}

	s := mcp.NewServer(
		&mcp.Implementation{Name: "hc-mcp", Version: version},
		&mcp.ServerOptions{HasTools: true},
	)
	t := &tools{store: store, hc: client}
	mcp.AddTool(s, &mcp.Tool{Name: cfg.Tools.Prefix + "machines", Description: machinesDescription}, t.machines)

	return s, nil
}
