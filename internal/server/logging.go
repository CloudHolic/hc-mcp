package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const logTimeout = 10 * time.Second

// logCalls records every tool call, including denied ones and calls to tools that do not exist,
// which never reach a tool handler.
func (t *tools) logCalls(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		call, ok := req.(*mcp.CallToolRequest)
		if method != "tools/call" || !ok {
			return next(ctx, method, req)
		}

		// A broken file is reported by the tool itself; its denial is still recorded with the last good settings.
		current, _ := t.store.Current()
		cfg := current
		if cfg == nil {
			cfg = t.store.LastGood()
		}

		s := cfg.Log
		if !s.Enabled {
			return next(ctx, method, req)
		}

		args := arguments(call.Params.Arguments)
		tool := strings.TrimPrefix(call.Params.Name, t.prefix)

		e := activity.NewEntry(tool, cfg.DeviceName, time.Now().In(cfg.Location()))
		e.Machine = machineArg(args)
		e.Target = stringArg(args, "terminal", "path")
		e.ArgsSummary = cut(summary(args), s.SummaryChars)

		on := logCore(current, e.Machine)

		if s.OnFailure == "deny" {
			e.Result = activity.Pending
			if err := t.put(ctx, s, on, e); err != nil {
				return t.refuse(ctx, s, on, e, err), nil
			}
		}

		res, err := next(ctx, method, req)
		outcome(&e, res, err, s.SummaryChars)

		if err := t.record(ctx, s, on, e); err != nil {
			warn(res, "activity log: "+err.Error())
		}

		return res, err
	}
}

// logCore names the machine whose core keeps the record of a call about machine, or is empty for this core.
// A machine the configuration does not allow is never contacted, not even for the record.
func logCore(current *config.Config, machine *string) string {
	if current == nil || machine == nil || !current.Policy(*machine).Allowed {
		return ""
	}

	return *machine
}

// refuse answers a call that must not run because its record could not be written.
// When the failure was on another machine, this core can still keep the refusal.
func (t *tools) refuse(ctx context.Context, s config.Log, on string, e activity.Entry, cause error) *mcp.CallToolResult {
	fmt.Fprintf(os.Stderr, "hc-mcp: activity log: %v\n", cause)

	res := &mcp.CallToolResult{}
	res.SetError(denied("the activity log cannot be written (log.on_failure is %q): %v", s.OnFailure, cause))

	if on != "" {
		outcome(&e, res, nil, s.SummaryChars)
		if err := t.put(ctx, s, "", e); err != nil {
			warn(res, "activity log: "+err.Error())
		}
	}

	return res
}

// record writes entries to the core of machine on, falling back to this core.
// It reports the fallback as an error too, since the machine's own log then lacks them.
func (t *tools) record(ctx context.Context, s config.Log, on string, entries ...activity.Entry) error {
	err := t.put(ctx, s, on, entries...)
	if err == nil {
		return nil
	}

	if on == "" {
		return fmt.Errorf("not written: %w", err)
	}

	if local := t.put(ctx, s, "", entries...); local != nil {
		return fmt.Errorf("not written on %s: %w; nor on the local machine: %w", machineLabel(on), err, local)
	}

	return fmt.Errorf("written on the local machine because %s failed: %w", machineLabel(on), err)
}

// put outlives the request, so a call the client cancels is still recorded.
func (t *tools) put(ctx context.Context, s config.Log, on string, entries ...activity.Entry) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), logTimeout)
	defer cancel()

	return t.log.Put(ctx, s, on, entries...)
}

// outcome fills in how a call ended. Refusals by the configuration, including a broken file, count as denied.
func outcome(e *activity.Entry, res mcp.Result, err error, n int) {
	if err != nil {
		e.Result, e.Detail = activity.Failed, cut(err.Error(), n)
		return
	}

	r, ok := res.(*mcp.CallToolResult)
	if !ok || r == nil {
		e.Result = activity.OK
		return
	}

	if r.IsError {
		cause := r.GetError()
		e.Result = activity.Failed
		if errors.Is(cause, errDenied) || errors.Is(cause, config.ErrInvalid) {
			e.Result = activity.Denied
		}

		msg := firstText(r)
		if cause != nil {
			msg = cause.Error()
		}

		e.Detail = cut(msg, n)
		return
	}

	e.Result = activity.OK

	var out struct {
		Address string `json:"address"`
	}

	if raw, ok := r.StructuredContent.(json.RawMessage); ok && json.Unmarshal(raw, &out) == nil && out.Address != "" {
		e.Target = out.Address
	}
}

// arguments reads the call's arguments as an object.
// Anything else is left to the tool's input validation, which reports it, so the entry just has no arguments.
func arguments(raw json.RawMessage) map[string]json.RawMessage {
	var args map[string]json.RawMessage
	if json.Unmarshal(raw, &args) != nil {
		return nil
	}

	return args
}

// stringArg returns the first of keys whose argument is a string.
func stringArg(args map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		var v string
		if json.Unmarshal(args[k], &v) == nil {
			return v
		}
	}

	return ""
}

// machineArg is nil for calls that are not about one machine.
func machineArg(args map[string]json.RawMessage) *string {
	for _, k := range []string{"machine", "terminal"} {
		var v string
		if json.Unmarshal(args[k], &v) != nil {
			continue
		}

		if k == "terminal" {
			v = hc.MachineOf(v)
		}

		return &v
	}

	return nil
}

// summary leaves out what the entry already holds and replaces file contents with their size.
func summary(args map[string]json.RawMessage) string {
	rest := make(map[string]json.RawMessage, len(args))
	for k, v := range args {
		if k != "machine" && k != "terminal" && k != "path" {
			rest[k] = v
		}
	}

	var data string
	if json.Unmarshal(rest["data"], &data) == nil {
		rest["data"] = json.RawMessage(`"<` + strconv.Itoa(len(data)) + ` bytes>"`)
	}

	var edits []json.RawMessage
	if json.Unmarshal(rest["edits"], &edits) == nil && edits != nil {
		rest["edits"] = json.RawMessage(`"<` + strconv.Itoa(len(edits)) + ` edits>"`)
	}

	if len(rest) == 0 {
		return ""
	}

	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rest); err != nil {
		return "unreadable arguments: " + err.Error()
	}

	return string(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
}

// cut keeps at most n runes, ending a shortened text with an ellipsis.
func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n-1]) + "…"
}

func firstText(r *mcp.CallToolResult) string {
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			return tc.Text
		}
	}

	return ""
}

// warn reports a logging problem on stderr and in the result, without changing whether the call succeeded.
// A successful result carries it in its warning field, which every result type has.
func warn(res mcp.Result, msg string) {
	fmt.Fprintf(os.Stderr, "hc-mcp: %s\n", msg)

	r, ok := res.(*mcp.CallToolResult)
	if !ok || r == nil {
		return
	}

	if r.IsError {
		for _, c := range r.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				tc.Text += "; " + msg
				return
			}
		}

		r.Content = append(r.Content, &mcp.TextContent{Text: msg})
		return
	}

	raw, ok := r.StructuredContent.(json.RawMessage)
	var out map[string]json.RawMessage
	if !ok || json.Unmarshal(raw, &out) != nil {
		r.Content = append(r.Content, &mcp.TextContent{Text: msg})
		return
	}

	var prev string
	if json.Unmarshal(out["warning"], &prev) == nil && prev != "" {
		msg = prev + "; " + msg
	}

	w, err := json.Marshal(msg)
	if err == nil {
		out["warning"] = w
		raw, err = json.Marshal(out)
	}
	if err != nil {
		r.Content = append(r.Content, &mcp.TextContent{Text: msg})
		return
	}

	r.StructuredContent = raw
	r.Content = []mcp.Content{&mcp.TextContent{Text: string(raw)}}
}
