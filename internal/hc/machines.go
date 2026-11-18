package hc

import "context"

// Machine is one machine this core has added.
type Machine struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	Version   string `json:"version"`
	Temporary bool   `json:"temporary"`
}

// ExecParams runs one shell line without a terminal. An empty On means the local machine.
type ExecParams struct {
	Line    string  `json:"line"`
	Cwd     string  `json:"cwd,omitempty"`
	On      string  `json:"on,omitempty"`
	Timeout float64 `json:"timeout,omitempty"`
}

// ExecResult is how a program run by Exec ended and what it wrote.
// Stdout and Stderr are bytes because hc sends them as base64.
type ExecResult struct {
	Code      *int   `json:"code"`
	Signal    *int   `json:"signal"`
	Stdout    []byte `json:"stdout"`
	Stderr    []byte `json:"stderr"`
	Truncated bool   `json:"truncated"`
	TimedOut  bool   `json:"timed_out"`
	Ms        int64  `json:"ms"`
}

// MachineList returns the machines this core has added.
// The local machine is never among them.
func (c *Client) MachineList(ctx context.Context) ([]Machine, error) {
	var out struct {
		Machines []Machine `json:"machines"`
	}

	if err := c.Call(ctx, "machine.list", nil, &out); err != nil {
		return nil, err
	}

	return out.Machines, nil
}

// Exec runs a shell line and waits for it to end.
// A nonzero exit or a timeout is a result, not an error.
func (c *Client) Exec(ctx context.Context, p ExecParams) (ExecResult, error) {
	var out ExecResult
	err := c.Call(ctx, "machine.exec", p, &out)
	return out, err
}
