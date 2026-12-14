package activity

import (
	"context"
	"encoding/json"
	"slices"
	"time"
)

// Read returns the entries that the log document doc on the core of machine on holds about that machine,
// or every entry of this core when on is empty, and how many it skipped because they are malformed.
func (l *Log) Read(ctx context.Context, doc, on string) ([]Entry, int, error) {
	lines, _, err := l.load(ctx, doc, on)
	if err != nil {
		return nil, 0, err
	}

	var entries []Entry
	skipped := 0

	for _, line := range lines {
		var e Entry
		if json.Unmarshal(line, &e) != nil || e.ID == "" {
			skipped++
			continue
		}

		e.at, err = time.Parse(time.RFC3339, e.Ts)
		if err != nil {
			skipped++
			continue
		}

		if on != "" {
			// What that device did elsewhere is its own business, and its names mean nothing here.
			if e.Machine == nil || *e.Machine != "" {
				continue
			}

			e = e.seenFrom(on)
		}

		entries = append(entries, e)
	}

	return entries, skipped, nil
}

// Merge joins lists that Read returned into one, newest first, and keeps at most limit entries.
// It also reports whether older ones were left out.
func Merge(limit int, lists ...[]Entry) ([]Entry, bool) {
	all := []Entry{}
	index := map[string]int{}

	for _, e := range slices.Concat(lists...) {
		i, seen := index[e.ID]
		switch {
		case !seen:
			index[e.ID] = len(all)
			all = append(all, e)
		case all[i].Result == Pending:
			all[i] = e
		}
	}

	// Reversed first, so that of two entries with the same time the one written later leads.
	slices.Reverse(all)
	slices.SortStableFunc(all, func(a, b Entry) int { return b.at.Compare(a.at) })

	if len(all) > limit {
		return all[:limit], true
	}

	return all, false
}
