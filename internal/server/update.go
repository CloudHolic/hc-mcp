package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type updateResult struct {
	notice
	Version     string `json:"version" jsonschema:"the hc-mcp version running now"`
	Latest      string `json:"latest,omitempty" jsonschema:"the newest hc-mcp release"`
	Replaced    bool   `json:"replaced" jsonschema:"the executable now holds the newest release"`
	HowToUpdate string `json:"how_to_update,omitempty" jsonschema:"set when hc-mcp cannot replace itself: the command to run, or what to install"`
	Note        string `json:"note,omitempty" jsonschema:"what is left to do after a replacement"`
}

func (t *tools) selfUpdate(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, updateResult, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, updateResult{}, err
	}

	// tools.expose "all" lists the tool even when it is turned off.
	if !cfg.Update.Tool {
		return nil, updateResult{}, denied("update is turned off (update.tool)")
	}

	r, err := t.updates.Apply(ctx)
	if err != nil {
		return nil, updateResult{}, err
	}

	out := updateResult{notice: n, Version: r.Version, Latest: r.Latest, Replaced: r.Replaced}
	if r.Replaced {
		out.Note = "restart the client to use " + r.Latest
	} else {
		out.HowToUpdate = r.HowTo
	}

	return nil, out, nil
}
