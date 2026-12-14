package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

type fileInput struct {
	Machine string `json:"machine" jsonschema:"machine name from machines; empty for the local machine"`
	Path    string `json:"path" jsonschema:"absolute path; relative paths and ~ are not expanded"`
}

type fileReadInput struct {
	fileInput
	Offset *int `json:"offset,omitempty" jsonschema:"first line to return, from 1"`
	Limit  *int `json:"limit,omitempty" jsonschema:"at most this many lines (default file_read.default_lines)"`
}

type fileReadResult struct {
	notice
	Text  string `json:"text"`
	First int    `json:"first"`
	Last  int    `json:"last" jsonschema:"last line returned; below first when none"`
	Lines int    `json:"lines" jsonschema:"lines in the whole file"`
}

type fileWriteInput struct {
	fileInput
	Data string `json:"data" jsonschema:"the whole new content as text"`
}

type edit struct {
	Old string `json:"old" jsonschema:"exact text found exactly once in the file"`
	New string `json:"new"`
}

type fileEditInput struct {
	fileInput
	Edits []edit `json:"edits"`
}

type fileResult struct {
	notice
	Path  string `json:"path" jsonschema:"the file written, absolute"`
	Bytes int    `json:"bytes"`
}

// openFile checks what every file tool needs before it reaches hc.
func (t *tools) openFile(ctx context.Context, in fileInput, action string, allowed func(config.Permissions) bool) (*config.Config, notice, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, n, err
	}

	p, err := machinePolicy(cfg, in.Machine)
	if err != nil {
		return nil, n, err
	}

	if !allowed(p.Permissions) {
		return nil, n, denied("%s is not allowed on %s", action, machineLabel(in.Machine))
	}

	if !config.IsAbs(in.Path) {
		return nil, n, fmt.Errorf("path %q is not absolute; pass a full path without ~", in.Path)
	}

	if name := config.ShortName(in.Path); name != "" {
		return nil, n, fmt.Errorf("path %q: %q looks like a Windows short name; pass the long one", in.Path, name)
	}

	if config.CoreDocs(in.Path) {
		return nil, n, fmt.Errorf("%w: herdr-core's documents are never reachable through file tools", errDenied)
	}

	if in.Machine == "" {
		if err := t.guard.Check(ctx, in.Path); errors.Is(err, config.ErrProtected) {
			return nil, n, fmt.Errorf("%w: %w", errDenied, err)
		} else if err != nil {
			return nil, n, err
		}
	}

	if pattern := p.DeniedBy(in.Path); pattern != "" {
		return nil, n, denied("path %q matches deny_paths %q", in.Path, pattern)
	}

	return cfg, n, nil
}

func (t *tools) fileRead(ctx context.Context, _ *mcp.CallToolRequest, in fileReadInput) (*mcp.CallToolResult, fileReadResult, error) {
	if (in.Offset != nil && *in.Offset < 1) || (in.Limit != nil && *in.Limit < 1) {
		return nil, fileReadResult{}, errors.New("offset and limit must be at least 1")
	}

	cfg, n, err := t.openFile(ctx, in.fileInput, "file_read", func(p config.Permissions) bool { return p.FileRead })
	if err != nil {
		return nil, fileReadResult{}, err
	}

	limit := cfg.FileRead.DefaultLines
	if in.Limit != nil {
		limit = *in.Limit
	}

	offset := 0
	if in.Offset != nil {
		offset = *in.Offset
	}

	res, err := t.hc.FileRead(ctx, in.Machine, in.Path, offset, limit)
	if err != nil {
		return nil, fileReadResult{}, err
	}

	return nil, fileReadResult{notice: n, Text: res.Text, First: res.First, Last: res.Last, Lines: res.Lines}, nil
}

func (t *tools) fileWrite(ctx context.Context, _ *mcp.CallToolRequest, in fileWriteInput) (*mcp.CallToolResult, fileResult, error) {
	_, n, err := t.openFile(ctx, in.fileInput, "file_write", func(p config.Permissions) bool { return p.FileWrite })
	if err != nil {
		return nil, fileResult{}, err
	}

	res, err := t.hc.FileWrite(ctx, in.Machine, in.Path, []byte(in.Data))
	if err != nil {
		return nil, fileResult{}, err
	}

	return nil, fileResult{notice: n, Path: res.Path, Bytes: res.Bytes}, nil
}

func (t *tools) fileEdit(ctx context.Context, _ *mcp.CallToolRequest, in fileEditInput) (*mcp.CallToolResult, fileResult, error) {
	if len(in.Edits) == 0 {
		return nil, fileResult{}, errors.New("edits must not be empty")
	}

	_, n, err := t.openFile(ctx, in.fileInput, "file_edit", func(p config.Permissions) bool { return p.FileEdit })
	if err != nil {
		return nil, fileResult{}, err
	}

	edits := make([]hc.Edit, len(in.Edits))
	for i, e := range in.Edits {
		edits[i] = hc.Edit{Old: e.Old, New: e.New}
	}

	res, err := t.hc.FileEdit(ctx, in.Machine, in.Path, edits)
	if err != nil {
		return nil, fileResult{}, err
	}

	return nil, fileResult{notice: n, Path: res.Path, Bytes: res.Bytes}, nil
}
