// Package activity records tool calls in a document on the local core and in daily JSONL files.
package activity

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

// Results an Entry can carry.
const (
	OK      = "ok"
	Denied  = "denied"
	Failed  = "error"
	Pending = "pending"
)

const (
	attempts = 5

	// docLimit stays below hc's 1 MiB so that a difference in how hc measures the value never fails a write.
	docLimit = 1<<20 - 1024
)

// Entry is one record of the activity log. Its JSON form is read by herdr-app mods.
type Entry struct {
	ID          string  `json:"id"`
	Ts          string  `json:"ts"`
	Tool        string  `json:"tool"`
	Machine     *string `json:"machine"`
	Target      string  `json:"target"`
	ArgsSummary string  `json:"args_summary"`
	Result      string  `json:"result"`
	Detail      string  `json:"detail,omitempty"`
}

// NewEntry starts an entry for tool at the given time, with a fresh id.
func NewEntry(tool string, at time.Time) Entry {
	return Entry{
		ID:   rand.Text(),
		Ts:   at.Format("2006-01-02T15:04:05.000Z07:00"),
		Tool: tool,
	}
}

// Log writes entries to the log document on the local core and to the file archive in dir.
type Log struct {
	hc  *hc.Client
	dir string

	mu     sync.Mutex
	pruned string // date of the last successful prune
}

// New returns a Log that keeps its files in dir.
func New(client *hc.Client, dir string) *Log {
	return &Log{hc: client, dir: dir}
}

// Append adds entries to the end of the log.
func (l *Log) Append(ctx context.Context, s config.Log, entries ...Entry) error {
	if !s.Enabled || len(entries) == 0 {
		return nil
	}

	lines, err := encode(entries)
	if err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.archive(s.Files, entries, lines); err != nil {
		return err
	}

	return l.update(ctx, s, func(doc []json.RawMessage) []json.RawMessage {
		return append(doc, lines...)
	})
}

// Replace records the outcome of an entry first written as pending.
// The files only grow, so they get a second line with the same id;
// the document entry is replaced, or appended if it was trimmed away.
func (l *Log) Replace(ctx context.Context, s config.Log, e Entry) error {
	if !s.Enabled {
		return nil
	}

	lines, err := encode([]Entry{e})
	if err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.archive(s.Files, []Entry{e}, lines); err != nil {
		return err
	}

	return l.update(ctx, s, func(doc []json.RawMessage) []json.RawMessage {
		for i := len(doc) - 1; i >= 0; i-- {
			var probe struct {
				ID string `json:"id"`
			}

			if json.Unmarshal(doc[i], &probe) == nil && probe.ID == e.ID {
				doc[i] = lines[0]
				return doc
			}
		}

		return append(doc, lines[0])
	})
}

// Prune removes archive files older than the retention period, at most once per day.
// A failed attempt is tried again on the next call.
func (l *Log) Prune(s config.Log, now time.Time) error {
	if !s.Enabled || !s.Files.Enabled {
		return nil
	}

	day := now.Format(dateLayout)

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.pruned == day {
		return nil
	}

	if err := prune(l.dir, s.Files.RetentionDays, now); err != nil {
		return err
	}

	l.pruned = day
	return nil
}

func (l *Log) archive(s config.LogFiles, entries []Entry, lines []json.RawMessage) error {
	if !s.Enabled {
		return nil
	}

	for i, e := range entries {
		if err := appendLine(l.dir, s.MaxBytes, e.Ts[:len(dateLayout)], lines[i]); err != nil {
			return err
		}
	}

	return nil
}

// update rewrites the document with change applied, starting over when another writer got there first.
// Entries are kept as the bytes hc returned, so entries written by others survive without being parsed.
func (l *Log) update(ctx context.Context, s config.Log, change func([]json.RawMessage) []json.RawMessage) error {
	for range attempts {
		value, version, err := l.hc.DocGet(ctx, s.Doc)
		if err != nil {
			return err
		}

		var doc []json.RawMessage
		if json.Unmarshal(value, &doc) != nil {
			return fmt.Errorf("log doc %q does not hold an array", s.Doc)
		}

		_, err = l.hc.DocSet(ctx, s.Doc, trim(change(doc), s.Size), version)

		if e, ok := errors.AsType[*hc.Error](err); !ok || e.Kind != "conflict" {
			return err
		}
	}

	return fmt.Errorf("log doc %q kept changing", s.Doc)
}

// trim keeps the newest size entries, then drops more from the front while the document would exceed docLimit.
// The newest entry always stays, so an oversized one fails at hc instead of emptying the log.
func trim(doc []json.RawMessage, size int) []json.RawMessage {
	doc = doc[max(0, len(doc)-size):]

	n := 1 + len(doc)
	for _, r := range doc {
		n += len(r)
	}

	for len(doc) > 1 && n > docLimit {
		n -= len(doc[0]) + 1
		doc = doc[1:]
	}

	return doc
}

func encode(entries []Entry) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, len(entries))

	for i, e := range entries {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)

		// Summaries such as "<11 bytes>" stay readable in the files instead of becoming \u003c escapes.
		enc.SetEscapeHTML(false)
		if err := enc.Encode(e); err != nil {
			return nil, err
		}

		out[i] = bytes.TrimSuffix(b.Bytes(), []byte("\n"))
	}

	return out, nil
}
