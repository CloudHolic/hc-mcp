package hc

import (
	"context"
	"strings"
)

// Terminal is a terminal as hc reports it.
type Terminal struct {
	Address    string            `json:"address"`
	Name       *string           `json:"name"`
	Labels     map[string]string `json:"labels"`
	Argv       []string          `json:"argv"`
	Cwd        string            `json:"cwd"`
	State      string            `json:"state"`
	ExitCode   *int              `json:"exit_code"`
	Signal     *int              `json:"signal"`
	Reason     *string           `json:"reason"`
	CreatedMs  int64             `json:"created_ms"`
	FinishedMs *int64            `json:"finished_ms"`
	Foreground *Foreground       `json:"foreground"`
	Status     *Status           `json:"status"`
}

// Foreground is what runs in a terminal right now.
type Foreground struct {
	Name string   `json:"name"`
	Argv []string `json:"argv"`
	Cwd  string   `json:"cwd"`
}

// Status is the word a program reports about what it is doing.
type Status struct {
	State string `json:"state"`
}

// RunParams starts a terminal. An empty Line starts the machine's shell;
// an empty On means the local machine.
type RunParams struct {
	Line    string            `json:"line,omitempty"`
	Cwd     string            `json:"cwd,omitempty"`
	On      string            `json:"on,omitempty"`
	Name    string            `json:"name,omitempty"`
	Labels  map[string]string `json:"labels,omitempty"`
	Wait    bool              `json:"wait,omitempty"`
	Timeout float64           `json:"timeout,omitempty"`
}

// RunResult is a started terminal. With Wait, the outcome is in Wait,
// not in the terminal's own fields, which describe it at start.
type RunResult struct {
	Terminal
	Output string      `json:"output"`
	Wait   *WaitResult `json:"wait"`
}

// WaitResult tells how a wait ended. Ended is false on a timeout.
type WaitResult struct {
	Ended    bool    `json:"ended"`
	Reason   string  `json:"reason"`
	ExitCode *int    `json:"exit_code"`
	Signal   *int    `json:"signal"`
	Status   *string `json:"status"`
}

// ReadResult is a terminal's screen and history as text.
type ReadResult struct {
	Text     string `json:"text"`
	Complete bool   `json:"complete"`
}

// InterruptResult is the stop key that was pressed and what followed.
type InterruptResult struct {
	Key     string `json:"key"`
	Outcome string `json:"outcome"`
}

// MachineOf returns the machine a terminal address or name points at:
// the part before "/", or "" for the local machine.
func MachineOf(ref string) string {
	machine, _, found := strings.Cut(ref, "/")
	if !found {
		return ""
	}

	return machine
}

// Run starts a terminal with no parent, so no client running inside a terminal
// gets notes typed into its screen.
func (c *Client) Run(ctx context.Context, p RunParams) (RunResult, error) {
	params := struct {
		RunParams
		NoParent bool `json:"no_parent"`
		NoNotify bool `json:"no_notify"`
	}{p, true, true}

	var out RunResult
	err := c.Call(ctx, "terminal.run", params, &out)
	return out, err
}

// List returns live and finished terminals, local first, that carry all of labels.
func (c *Client) List(ctx context.Context, labels map[string]string) ([]Terminal, error) {
	params := struct {
		All    bool              `json:"all"`
		Labels map[string]string `json:"labels,omitempty"`
	}{true, labels}

	var out struct {
		Terminals []Terminal `json:"terminals"`
	}
	if err := c.Call(ctx, "terminal.list", params, &out); err != nil {
		return nil, err
	}

	return out.Terminals, nil
}

// Get returns one terminal, live or finished.
func (c *Client) Get(ctx context.Context, t string) (Terminal, error) {
	var out Terminal
	err := c.Call(ctx, "terminal.get", map[string]string{"terminal": t}, &out)
	return out, err
}

// Read returns the screen plus lines of history.
func (c *Client) Read(ctx context.Context, t string, lines int) (ReadResult, error) {
	params := struct {
		Terminal string `json:"terminal"`
		Lines    int    `json:"lines"`
	}{t, lines}

	var out ReadResult
	err := c.Call(ctx, "terminal.read", params, &out)
	return out, err
}

// Wait waits until the program stops working or, with output, until it prints that text.
func (c *Client) Wait(ctx context.Context, t string, timeout float64, output string) (WaitResult, error) {
	params := struct {
		Terminal string  `json:"terminal"`
		Timeout  float64 `json:"timeout"`
		Output   string  `json:"output,omitempty"`
	}{t, timeout, output}

	var out WaitResult
	err := c.Call(ctx, "terminal.wait", params, &out)
	return out, err
}

// Send pastes text and presses Enter.
func (c *Client) Send(ctx context.Context, t, text string) error {
	return c.Call(ctx, "terminal.send", map[string]string{"terminal": t, "text": text}, nil)
}

// Keys presses named keys.
func (c *Client) Keys(ctx context.Context, t string, keys []string) error {
	params := struct {
		Terminal string   `json:"terminal"`
		Keys     []string `json:"keys"`
	}{t, keys}

	return c.Call(ctx, "terminal.keys", params, nil)
}

// Interrupt presses the stop key and reports what happened.
func (c *Client) Interrupt(ctx context.Context, t string) (InterruptResult, error) {
	var out InterruptResult
	err := c.Call(ctx, "terminal.interrupt", map[string]string{"terminal": t}, &out)
	return out, err
}

// Kill ends the program and returns the terminal as it was left.
func (c *Client) Kill(ctx context.Context, t string) (Terminal, error) {
	var out Terminal
	err := c.Call(ctx, "terminal.kill", map[string]string{"terminal": t}, &out)
	return out, err
}

// Remove removes a finished terminal.
func (c *Client) Remove(ctx context.Context, t string) error {
	return c.Call(ctx, "terminal.rm", map[string]string{"terminal": t}, nil)
}
