// Package activity records tool calls in a document on the core of the machine they concern.
package activity

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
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
	From        string  `json:"from,omitempty"`
	Tool        string  `json:"tool"`
	Machine     *string `json:"machine"`
	Target      string  `json:"target"`
	ArgsSummary string  `json:"args_summary"`
	Result      string  `json:"result"`
	Detail      string  `json:"detail,omitempty"`

	at time.Time // Ts, once Read has parsed it
}

// NewEntry starts an entry for tool at the given time, with a fresh id.
// from names the device the call came from, and may be empty.
func NewEntry(tool, from string, at time.Time) Entry {
	return Entry{
		ID:   rand.Text(),
		Ts:   at.Format("2006-01-02T15:04:05.000Z07:00"),
		From: from,
		Tool: tool,
	}
}

// storedOn returns e as the core of machine on keeps it. Other devices may know that machine
// by another name, so the entry must not carry the name used here.
func (e Entry) storedOn(on string) Entry {
	if on == "" {
		return e
	}

	e.Machine = new("")
	if !strings.HasPrefix(e.Tool, "file_") {
		e.Target = strings.TrimPrefix(e.Target, on+"/")
	}

	return e
}

// seenFrom undoes storedOn: it returns an entry kept on the core of machine on under the names used here.
func (e Entry) seenFrom(on string) Entry {
	e.Machine = &on
	if e.Target != "" && !strings.HasPrefix(e.Tool, "file_") {
		e.Target = on + "/" + e.Target
	}

	return e
}

// Log reads and writes the log documents of cores.
type Log struct {
	hc *hc.Client

	mu    sync.Mutex
	turns map[string]chan struct{} // by machine; full while a write to its core is running
}

// New returns a Log that reaches cores through client.
func New(client *hc.Client) *Log {
	return &Log{hc: client, turns: map[string]chan struct{}{}}
}

// Put writes entries to the log on the core of machine on, or on this core when on is empty.
// An entry replaces the one with the same id; without one it goes to the end.
func (l *Log) Put(ctx context.Context, s config.Log, on string, entries ...Entry) error {
	if !s.Enabled || len(entries) == 0 {
		return nil
	}

	lines := make([]json.RawMessage, len(entries))
	for i, e := range entries {
		line, err := json.Marshal(e.storedOn(on))
		if err != nil {
			return err
		}

		lines[i] = line
	}

	done, err := l.turn(ctx, on)
	if err != nil {
		return err
	}
	defer done()

	return l.update(ctx, s.Doc, on, func(doc []json.RawMessage) []json.RawMessage {
		for i, e := range entries {
			if at := find(doc, e.ID); at >= 0 {
				doc[at] = lines[i]
			} else {
				doc = append(doc, lines[i])
			}
		}

		return trim(doc, s.Size)
	})
}

// turn waits until no other write to the same core is running, and returns what ends this one's turn.
// Waiting counts against ctx, so calls queued behind an unreachable machine give up together.
func (l *Log) turn(ctx context.Context, on string) (func(), error) {
	l.mu.Lock()
	t, ok := l.turns[on]
	if !ok {
		t = make(chan struct{}, 1)
		l.turns[on] = t
	}
	l.mu.Unlock()

	select {
	case t <- struct{}{}:
		return func() { <-t }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("waiting for an earlier log write: %w", ctx.Err())
	}
}

// Remove deletes the entries that match from the log document doc on the core of machine on, or on this core
// when on is empty, and returns how many. match sees entries as that core keeps them.
func (l *Log) Remove(ctx context.Context, doc, on string, match func(Entry) bool) (int, error) {
	n := 0
	err := l.update(ctx, doc, on, func(entries []json.RawMessage) []json.RawMessage {
		kept := slices.DeleteFunc(entries, func(raw json.RawMessage) bool {
			// A malformed entry is matched by whatever could be read of it, so that it can be removed too.
			var e Entry
			_ = json.Unmarshal(raw, &e)
			return match(e)
		})

		n = len(entries) - len(kept)
		if n == 0 {
			return nil
		}

		return kept
	})
	if err != nil {
		return 0, err
	}

	return n, nil
}

// update rewrites the document with change applied, starting over when another writer got there first.
// Nothing is written when change returns nil.
// Entries are kept as the bytes hc returned, so entries written by others survive without being parsed.
func (l *Log) update(ctx context.Context, doc, on string, change func([]json.RawMessage) []json.RawMessage) error {
	for range attempts {
		entries, version, err := l.load(ctx, doc, on)
		if err != nil {
			return err
		}

		entries = change(entries)
		if entries == nil {
			return nil
		}

		_, err = l.hc.DocSet(ctx, on, doc, entries, version)

		if e, ok := errors.AsType[*hc.Error](err); !ok || e.Kind != "conflict" {
			return err
		}
	}

	return fmt.Errorf("log doc %q kept changing", doc)
}

// load reads the log document doc from the core of machine on.
func (l *Log) load(ctx context.Context, doc, on string) ([]json.RawMessage, uint64, error) {
	value, version, err := l.hc.DocGet(ctx, on, doc)
	if err != nil {
		return nil, 0, err
	}

	var entries []json.RawMessage
	if json.Unmarshal(value, &entries) != nil {
		return nil, 0, fmt.Errorf("log doc %q does not hold an array", doc)
	}

	return entries, version, nil
}

// find returns the position of the entry with id, or -1.
func find(doc []json.RawMessage, id string) int {
	return slices.IndexFunc(doc, func(raw json.RawMessage) bool {
		var e struct {
			ID string `json:"id"`
		}

		return json.Unmarshal(raw, &e) == nil && e.ID == id
	})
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
