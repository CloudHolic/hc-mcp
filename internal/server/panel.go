package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type panelInput struct {
	Machine string `json:"machine" jsonschema:"machine name from machines; empty for the local machine"`
}

type panelResult struct {
	notice
}

func (t *tools) panel(ctx context.Context, _ *mcp.CallToolRequest, in panelInput) (*mcp.CallToolResult, panelResult, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, panelResult{}, err
	}

	// This is where the user repairs broken settings, so it must open without them.
	if err := reach(cfg, in.Machine); err != nil {
		return nil, panelResult{}, err
	}

	if err := t.spaces.Show(ctx, in.Machine, cfg.SpaceName); err != nil {
		return nil, panelResult{}, err
	}

	return nil, panelResult{n}, nil
}
