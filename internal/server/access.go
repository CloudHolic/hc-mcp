package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

// errDenied marks a call refused by the configuration, so that the activity log can tell it from a failure.
var errDenied = errors.New("denied")

// notice carries a configuration warning into every result.
type notice struct {
	Warning string `json:"warning,omitempty" jsonschema:"set when the configuration file is broken and the last good one is in use"`
}

func (n *notice) add(msg string) {
	if n.Warning != "" {
		n.Warning += "; "
	}
	n.Warning += msg
}

func (t *tools) config() (*config.Config, notice, error) {
	cfg, err := t.store.Current()
	if cfg == nil {
		return nil, notice{}, err
	}

	var n notice
	if err != nil {
		n.Warning = err.Error()
	}

	return cfg, n, nil
}

func denied(format string, args ...any) error {
	return fmt.Errorf("%w: "+format+"; ask the user to change it in herdr-app", append([]any{errDenied}, args...)...)
}

func machineLabel(machine string) string {
	if machine == "" {
		return "the local machine"
	}

	return fmt.Sprintf("machine %q", machine)
}

func machinePolicy(cfg *config.Config, machine string) (config.Policy, error) {
	p := cfg.Policy(machine)
	if !p.Allowed {
		return p, denied("%s is not allowed", machineLabel(machine))
	}

	return p, nil
}

func owned(cfg *config.Config, term hc.Terminal) bool {
	return term.Labels["owner"] == cfg.Owner
}

// access names one permission row: its switch for this server's own terminals and for the others.
type access struct {
	action string
	own    func(config.Permissions) bool
	others func(config.Permissions) bool
}

var (
	listAccess = access{
		"list",
		func(p config.Permissions) bool { return p.Own.List },
		func(p config.Permissions) bool { return p.Others.List },
	}
	readAccess = access{
		"read",
		func(p config.Permissions) bool { return p.Own.Read },
		func(p config.Permissions) bool { return p.Others.Read },
	}
	waitAccess = access{
		"wait",
		func(p config.Permissions) bool { return p.Own.Wait },
		func(p config.Permissions) bool { return p.Others.Wait },
	}
	inputAccess = access{
		"input",
		func(p config.Permissions) bool { return p.Own.Input },
		func(p config.Permissions) bool { return p.Others.Input },
	}
	killAccess = access{
		"kill",
		func(p config.Permissions) bool { return p.Own.Kill },
		func(p config.Permissions) bool { return p.Others.Kill },
	}
)

func (a access) allows(p config.Permissions, own bool) bool {
	if own {
		return a.own(p)
	}

	return a.others(p)
}

// either reports whether a is on for this server's own terminals or for the others.
func (a access) either(p config.Permissions) bool {
	return a.own(p) || a.others(p)
}

// open loads the configuration and returns the terminal ref points at, once its machine is allowed and a permits acting on it.
func (t *tools) open(ctx context.Context, ref string, a access) (*config.Config, notice, hc.Terminal, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, n, hc.Terminal{}, err
	}

	machine := hc.MachineOf(ref)
	p, err := machinePolicy(cfg, machine)
	if err != nil {
		return nil, n, hc.Terminal{}, err
	}

	term, err := t.hc.Get(ctx, ref)
	if err != nil {
		return nil, n, hc.Terminal{}, err
	}

	if err := a.require(cfg, p.Permissions, term); err != nil {
		return nil, n, hc.Terminal{}, err
	}

	return cfg, n, term, nil
}

func (a access) require(cfg *config.Config, p config.Permissions, term hc.Terminal) error {
	own := owned(cfg, term)
	if a.allows(p, own) {
		return nil
	}

	whose := "other terminals"
	if own {
		whose = "terminals this server started"
	}

	return denied("%s is not allowed on %s on %s", a.action, whose, machineLabel(hc.MachineOf(term.Address)))
}

type terminalEntry struct {
	Address  string   `json:"address" jsonschema:"pass to other tools"`
	Machine  string   `json:"machine" jsonschema:"empty for the local machine"`
	Name     string   `json:"name"`
	Own      bool     `json:"own" jsonschema:"started by this server"`
	Purpose  string   `json:"purpose"`
	Cwd      string   `json:"cwd" jsonschema:"where it started"`
	State    string   `json:"state" jsonschema:"live or finished"`
	ExitCode *int     `json:"exit_code,omitempty"`
	Reason   *string  `json:"reason,omitempty" jsonschema:"why it finished"`
	Started  string   `json:"started"`
	Finished *string  `json:"finished,omitempty"`
	Running  *string  `json:"running,omitempty" jsonschema:"the program in the foreground now, such as sh or vim"`
	Command  []string `json:"command" jsonschema:"what it was started with"`
}

func terminalView(cfg *config.Config, term hc.Terminal) terminalEntry {
	e := terminalEntry{
		Address:  term.Address,
		Machine:  hc.MachineOf(term.Address),
		Own:      owned(cfg, term),
		Purpose:  term.Labels["purpose"],
		Cwd:      term.Cwd,
		State:    term.State,
		ExitCode: term.ExitCode,
		Reason:   term.Reason,
		Started:  timestamp(term.CreatedMs, cfg.Location()),
		Command:  nonNil(term.Argv),
	}

	if term.Name != nil {
		e.Name = *term.Name
	}

	if term.FinishedMs != nil {
		f := timestamp(*term.FinishedMs, cfg.Location())
		e.Finished = &f
	}

	if term.Foreground != nil {
		e.Running = &term.Foreground.Name
	}

	return e
}

func timestamp(ms int64, loc *time.Location) string {
	return time.UnixMilli(ms).In(loc).Format(time.RFC3339)
}
