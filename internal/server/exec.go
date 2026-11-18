package server

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const execDescription = "Run a shell line on a machine without a terminal and return its exit code and output. herdr-app does not show it; use run when the user should see the command."

type execInput struct {
	Machine string  `json:"machine" jsonschema:"machine name from machines; empty for the local machine"`
	Cmd     string  `json:"cmd" jsonschema:"shell line, run by sh -c, or cmd.exe on Windows"`
	Cwd     *string `json:"cwd,omitempty" jsonschema:"absolute working directory; defaults to the home directory on a remote machine"`
}

type execResult struct {
	notice
	ExitCode  *int   `json:"exit_code,omitempty" jsonschema:"absent when a signal ended it"`
	Signal    *int   `json:"signal,omitempty"`
	TimedOut  bool   `json:"timed_out,omitempty" jsonschema:"it ran out of time and was ended"`
	Ms        int64  `json:"ms"`
	Stdout    string `json:"stdout,omitempty" jsonschema:"the last lines it wrote"`
	Stderr    string `json:"stderr,omitempty" jsonschema:"the last lines it wrote"`
	Truncated bool   `json:"truncated,omitempty" jsonschema:"earlier output was cut; narrow the command to see more"`
}

func (t *tools) exec(ctx context.Context, _ *mcp.CallToolRequest, in execInput) (*mcp.CallToolResult, execResult, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, execResult{}, err
	}

	p, err := machinePolicy(cfg, in.Machine)
	if err != nil {
		return nil, execResult{}, err
	}

	if !p.Permissions.Exec {
		return nil, execResult{}, denied("exec is not allowed on %s", machineLabel(in.Machine))
	}

	if strings.TrimSpace(in.Cmd) == "" {
		return nil, execResult{}, errors.New("cmd must not be empty")
	}

	cwd := deref(in.Cwd)
	if err := p.CheckCwd(cwd); err != nil {
		return nil, execResult{}, denied("%v", err)
	}

	res, err := t.hc.Exec(ctx, hc.ExecParams{
		Line:    in.Cmd,
		Cwd:     cwd,
		On:      in.Machine,
		Timeout: float64(p.ExecTimeoutSeconds),
	})
	if err != nil {
		return nil, execResult{}, err
	}

	stdout, cutOut := tail(string(res.Stdout), cfg.Run.TailLines)
	stderr, cutErr := tail(string(res.Stderr), cfg.Run.TailLines)

	return nil, execResult{
		notice:    n,
		ExitCode:  res.Code,
		Signal:    res.Signal,
		TimedOut:  res.TimedOut,
		Ms:        res.Ms,
		Stdout:    stdout,
		Stderr:    stderr,
		Truncated: res.Truncated || cutOut || cutErr,
	}, nil
}
