package server

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const (
	lsDescription        = "List terminals with their address, name, purpose and state."
	getDescription       = "Show one terminal."
	readDescription      = "Read a terminal's screen and recent history."
	waitDescription      = "Wait until a terminal's program finishes, or until it prints the given text."
	sendDescription      = "Type text into a terminal and press Enter."
	keysDescription      = "Press named keys in a terminal, such as enter, esc, up or ctrl+c."
	interruptDescription = "Press the stop key in a terminal and report what happened."
	killDescription      = "End the program in a terminal."
	rmDescription        = "Remove a finished terminal."
)

type lsInput struct {
	Machine *string `json:"machine,omitempty" jsonschema:"only this machine; empty for the local machine; omit for every allowed machine"`
}

type lsResult struct {
	notice
	Terminals []terminalEntry `json:"terminals"`
}

type terminalInput struct {
	Terminal string `json:"terminal" jsonschema:"address like t7 or machine/t7, or a name (machine/name on another machine)"`
}

type terminalResult struct {
	notice
	terminalEntry
}

type readInput struct {
	terminalInput
	Lines *int `json:"lines,omitempty" jsonschema:"lines of history above the screen (default read.default_lines)"`
}

type readResult struct {
	notice
	Text     string `json:"text"`
	Complete bool   `json:"complete" jsonschema:"false when part of what was asked for may be missing"`
}

type waitInput struct {
	terminalInput
	Timeout *float64 `json:"timeout,omitempty" jsonschema:"seconds before returning while it still runs (default wait.default_seconds)"`
	Output  *string  `json:"output,omitempty" jsonschema:"return once the terminal prints this text; use it after send to a shell"`
}

type waitResult struct {
	notice
	Ended    bool    `json:"ended" jsonschema:"false when it was still running at the timeout"`
	Reason   string  `json:"reason" jsonschema:"exit, status, output, or timeout"`
	ExitCode *int    `json:"exit_code,omitempty"`
	Status   *string `json:"status,omitempty" jsonschema:"the program's own word for what it is doing"`
}

type sendInput struct {
	terminalInput
	Text string `json:"text" jsonschema:"pasted, then submitted with Enter"`
}

type keysInput struct {
	terminalInput
	Keys []string `json:"keys" jsonschema:"key names: enter, esc, tab, up, ctrl+c, alt+x, f5, a, ..."`
}

type interruptResult struct {
	notice
	Key     string `json:"key" jsonschema:"the key pressed"`
	Outcome string `json:"outcome" jsonschema:"stopped, exited, still_working, or unknown"`
}

type rmResult struct {
	notice
	Removed string `json:"removed"`
}

func (t *tools) ls(ctx context.Context, _ *mcp.CallToolRequest, in lsInput) (*mcp.CallToolResult, lsResult, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, lsResult{}, err
	}

	if in.Machine != nil {
		if _, err := machinePolicy(cfg, *in.Machine); err != nil {
			return nil, lsResult{}, err
		}
	}

	all, err := t.hc.List(ctx, nil)
	if err != nil {
		return nil, lsResult{}, err
	}

	out := lsResult{notice: n, Terminals: []terminalEntry{}}
	for _, term := range all {
		machine := hc.MachineOf(term.Address)
		if in.Machine != nil && machine != *in.Machine {
			continue
		}

		if p := cfg.Policy(machine); p.Allowed && listAccess.allows(p.Permissions, owned(cfg, term)) {
			out.Terminals = append(out.Terminals, terminalView(cfg, term))
		}
	}

	return nil, out, nil
}

func (t *tools) get(ctx context.Context, _ *mcp.CallToolRequest, in terminalInput) (*mcp.CallToolResult, terminalResult, error) {
	cfg, n, term, err := t.open(ctx, in.Terminal, readAccess)
	if err != nil {
		return nil, terminalResult{}, err
	}

	return nil, terminalResult{n, terminalView(cfg, term)}, nil
}

func (t *tools) read(ctx context.Context, _ *mcp.CallToolRequest, in readInput) (*mcp.CallToolResult, readResult, error) {
	if in.Lines != nil && *in.Lines < 0 {
		return nil, readResult{}, errors.New("lines must not be negative")
	}

	cfg, n, term, err := t.open(ctx, in.Terminal, readAccess)
	if err != nil {
		return nil, readResult{}, err
	}

	lines := cfg.Read.DefaultLines
	if in.Lines != nil {
		lines = *in.Lines
	}

	res, err := t.hc.Read(ctx, term.Address, lines)
	if err != nil {
		return nil, readResult{}, err
	}

	return nil, readResult{n, res.Text, res.Complete}, nil
}

func (t *tools) wait(ctx context.Context, _ *mcp.CallToolRequest, in waitInput) (*mcp.CallToolResult, waitResult, error) {
	if in.Timeout != nil && *in.Timeout <= 0 {
		return nil, waitResult{}, errors.New("timeout must be positive")
	}

	cfg, n, term, err := t.open(ctx, in.Terminal, waitAccess)
	if err != nil {
		return nil, waitResult{}, err
	}

	timeout := float64(cfg.Wait.DefaultSeconds)
	if in.Timeout != nil {
		timeout = *in.Timeout
	}

	res, err := t.hc.Wait(ctx, term.Address, timeout, deref(in.Output))
	if err != nil {
		return nil, waitResult{}, err
	}

	return nil, waitResult{n, res.Ended, res.Reason, res.ExitCode, res.Status}, nil
}

func (t *tools) send(ctx context.Context, _ *mcp.CallToolRequest, in sendInput) (*mcp.CallToolResult, notice, error) {
	if in.Text == "" {
		return nil, notice{}, errors.New("text must not be empty")
	}

	_, n, term, err := t.open(ctx, in.Terminal, inputAccess)
	if err != nil {
		return nil, notice{}, err
	}

	return nil, n, t.hc.Send(ctx, term.Address, in.Text)
}

func (t *tools) keys(ctx context.Context, _ *mcp.CallToolRequest, in keysInput) (*mcp.CallToolResult, notice, error) {
	if len(in.Keys) == 0 {
		return nil, notice{}, errors.New("keys must not be empty")
	}

	_, n, term, err := t.open(ctx, in.Terminal, inputAccess)
	if err != nil {
		return nil, notice{}, err
	}

	return nil, n, t.hc.Keys(ctx, term.Address, in.Keys)
}

func (t *tools) interrupt(ctx context.Context, _ *mcp.CallToolRequest, in terminalInput) (*mcp.CallToolResult, interruptResult, error) {
	_, n, term, err := t.open(ctx, in.Terminal, inputAccess)
	if err != nil {
		return nil, interruptResult{}, err
	}

	res, err := t.hc.Interrupt(ctx, term.Address)
	if err != nil {
		return nil, interruptResult{}, err
	}

	return nil, interruptResult{n, res.Key, res.Outcome}, nil
}

func (t *tools) kill(ctx context.Context, _ *mcp.CallToolRequest, in terminalInput) (*mcp.CallToolResult, terminalResult, error) {
	cfg, n, term, err := t.open(ctx, in.Terminal, killAccess)
	if err != nil {
		return nil, terminalResult{}, err
	}

	killed, err := t.hc.Kill(ctx, term.Address)
	if err != nil {
		return nil, terminalResult{}, err
	}

	return nil, terminalResult{n, terminalView(cfg, killed)}, nil
}

func (t *tools) rm(ctx context.Context, _ *mcp.CallToolRequest, in terminalInput) (*mcp.CallToolResult, rmResult, error) {
	_, n, term, err := t.open(ctx, in.Terminal, killAccess)
	if err != nil {
		return nil, rmResult{}, err
	}

	if err := t.hc.Remove(ctx, term.Address); err != nil {
		return nil, rmResult{}, err
	}

	return nil, rmResult{n, term.Address}, nil
}
