package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const (
	maxName   = 32
	maxSuffix = 99
)

var (
	nameValue = regexp.MustCompile(`^[a-z0-9_-]+$`)
	nonSlug   = regexp.MustCompile(`[^a-z0-9]+`)
)

type runInput struct {
	Machine string  `json:"machine" jsonschema:"machine name from machines; empty for the local machine"`
	Purpose string  `json:"purpose" jsonschema:"why this runs, shown to the user"`
	Cmd     *string `json:"cmd,omitempty" jsonschema:"shell line; omit to start the machine's shell"`
	Cwd     *string `json:"cwd,omitempty" jsonschema:"working directory; defaults to the home directory on a remote machine"`
	Name    *string `json:"name,omitempty" jsonschema:"terminal name without the server's prefix: a-z 0-9 - _"`
	Wait    *bool   `json:"wait,omitempty" jsonschema:"wait for it to finish (default true; never with cmd omitted)"`
}

type runResult struct {
	notice
	Address   string `json:"address" jsonschema:"pass to other tools"`
	Name      string `json:"name"`
	State     string `json:"state" jsonschema:"running, or finished"`
	ExitCode  *int   `json:"exit_code,omitempty"`
	Reason    string `json:"reason,omitempty" jsonschema:"how the wait ended: exit, status, ..."`
	Output    string `json:"output,omitempty" jsonschema:"the last lines of its output"`
	Truncated bool   `json:"truncated,omitempty" jsonschema:"earlier output was cut; use read for more"`
	Prefer    string `json:"prefer" jsonschema:"start a new terminal per command (new) or reuse an existing one (reuse)"`
}

func (t *tools) run(ctx context.Context, _ *mcp.CallToolRequest, in runInput) (*mcp.CallToolResult, runResult, error) {
	cfg, n, err := t.config()
	if err != nil {
		return nil, runResult{}, err
	}

	p, err := machinePolicy(cfg, in.Machine)
	if err != nil {
		return nil, runResult{}, err
	}

	if !p.Permissions.Own.Run {
		return nil, runResult{}, denied("run is not allowed on %s", machineLabel(in.Machine))
	}

	purpose := strings.TrimSpace(in.Purpose)
	if purpose == "" {
		return nil, runResult{}, errors.New("purpose must not be empty")
	}

	if in.Cmd != nil && strings.TrimSpace(*in.Cmd) == "" {
		return nil, runResult{}, errors.New("cmd must not be empty; omit it to start the shell")
	}

	cwd := deref(in.Cwd)
	if err := p.CheckCwd(cwd); err != nil {
		return nil, runResult{}, denied("%v", err)
	}

	base, err := baseName(cfg.NamePrefix, in.Name, purpose)
	if err != nil {
		return nil, runResult{}, err
	}

	spaceID, err := t.spaces.ForRun(ctx, in.Machine, cfg.SpaceName)
	if err != nil {
		return nil, runResult{}, err
	}
	if spaceID == "" && !cfg.AllowWithoutSpace {
		return nil, runResult{}, denied("herdr-app has no hc-mcp space for %s and can't make one now (open herdr-app, or check that herdr-app is on PATH)", machineLabel(in.Machine))
	}

	labels := map[string]string{"owner": cfg.Owner, "purpose": purpose}
	if spaceID != "" {
		labels["herdr.space"] = spaceID
	}

	params := hc.RunParams{Line: deref(in.Cmd), Cwd: cwd, On: in.Machine, Labels: labels}
	// A shell never finishes, so waiting on one would only burn the timeout.
	if in.Cmd != nil && (in.Wait == nil || *in.Wait) {
		params.Wait = true
		params.Timeout = float64(cfg.Run.WaitSeconds)
	}

	res, err := t.start(ctx, params, cfg.NamePrefix, base, cfg.Run.OnNameConflict)
	if err != nil {
		return nil, runResult{}, err
	}

	out := runResult{notice: n, Address: res.Address, Name: deref(res.Name), State: "running", Prefer: cfg.Run.Prefer}
	if res.Wait != nil && res.Wait.Ended {
		out.State = "finished"
		out.ExitCode = res.Wait.ExitCode
		out.Reason = res.Wait.Reason
		out.Output, out.Truncated = tail(res.Output, cfg.Run.TailLines)
	}

	if err := t.prune(ctx, cfg, in.Machine); err != nil {
		fmt.Fprintf(os.Stderr, "hc-mcp: cleanup on %s: %v\n", machineLabel(in.Machine), err)
		out.add("cleanup: " + err.Error())
	}

	return nil, out, nil
}

// baseName returns the name to try first, without the prefix.
func baseName(prefix string, name *string, purpose string) (string, error) {
	room := maxName - len(prefix)
	if name != nil {
		if !nameValue.MatchString(*name) || len(*name) > room {
			return "", fmt.Errorf("name %q must be 1-%d characters of a-z 0-9 - _", *name, room)
		}

		return *name, nil
	}

	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(purpose), "-"), "-")
	if slug == "" {
		slug = "run"
	}

	return fit(slug, room), nil
}

func fit(s string, n int) string {
	if len(s) > n {
		s = strings.TrimRight(s[:n], "-")
	}

	return s
}

// start runs p under prefix+base, numbering the name while it is taken if onConflict allows.
func (t *tools) start(ctx context.Context, p hc.RunParams, prefix, base, onConflict string) (hc.RunResult, error) {
	p.Name = prefix + base
	res, err := t.hc.Run(ctx, p)

	for i := 2; onConflict == "suffix" && nameTaken(err) && i <= maxSuffix; i++ {
		suffix := "-" + strconv.Itoa(i)
		p.Name = prefix + fit(base, maxName-len(prefix)-len(suffix)) + suffix
		res, err = t.hc.Run(ctx, p)
	}

	return res, err
}

func nameTaken(err error) bool {
	e, ok := errors.AsType[*hc.Error](err)
	return ok && e.Kind == "name_taken"
}

// tail keeps the last n lines of out, after the blank rows a terminal screen leaves below it.
func tail(out string, n int) (string, bool) {
	out = strings.TrimRight(out, " \t\r\n")
	if out == "" {
		return "", false
	}

	lines := strings.Split(out, "\n")
	if len(lines) <= n {
		return out, false
	}

	return strings.Join(lines[len(lines)-n:], "\n"), true
}

// prune removes this owner's finished terminals on machine beyond run.keep_finished, keeping the newest.
func (t *tools) prune(ctx context.Context, cfg *config.Config, machine string) error {
	keep := cfg.Run.KeepFinished
	if keep == 0 {
		return nil
	}

	all, err := t.hc.List(ctx, map[string]string{"owner": cfg.Owner})
	if err != nil {
		return err
	}

	var finished []hc.Terminal
	for _, term := range all {
		if term.State == "finished" && owned(cfg, term) && hc.MachineOf(term.Address) == machine {
			finished = append(finished, term)
		}
	}

	if len(finished) <= keep {
		return nil
	}

	slices.SortFunc(finished, func(a, b hc.Terminal) int {
		return cmp.Compare(finishedAt(b), finishedAt(a))
	})

	now := time.Now().In(cfg.Location())

	var errs []error
	var entries []activity.Entry

	for _, term := range finished[keep:] {
		e := activity.NewEntry("cleanup", now)
		e.Machine = &machine
		e.Target = term.Address
		e.Result = activity.OK
		e.Detail = fmt.Sprintf("keep_finished=%d", keep)

		if err := t.hc.Remove(ctx, term.Address); err != nil {
			errs = append(errs, err)
			e.Result, e.Detail = activity.Failed, cut(err.Error(), cfg.Log.SummaryChars)
		}

		entries = append(entries, e)
	}

	logCtx, cancel := logContext(ctx)
	defer cancel()

	if err := t.log.Append(logCtx, cfg.Log, entries...); err != nil {
		errs = append(errs, fmt.Errorf("activity log: %w", err))
	}

	return errors.Join(errs...)
}

func finishedAt(term hc.Terminal) int64 {
	if term.FinishedMs == nil {
		return 0
	}

	return *term.FinishedMs
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
