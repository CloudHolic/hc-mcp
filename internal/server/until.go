package server

import (
	"context"
	"strings"
	"time"
)

const (
	firstPoll = 200 * time.Millisecond
	maxPoll   = time.Second
)

// sendUntil sends text, then reads the screen until a new line starting with marker appears.
func (t *tools) sendUntil(ctx context.Context, addr, text, marker string, timeout time.Duration, tailLines int) (sendResult, error) {
	lines, err := t.screen(ctx, addr)
	if err != nil {
		return sendResult{}, err
	}

	seen, _ := markerLines(lines, marker)

	if err := t.hc.Send(ctx, addr, text); err != nil {
		return sendResult{}, err
	}

	deadline := time.Now().Add(timeout)
	delay := firstPoll

	for {
		lines, err = t.screen(ctx, addr)
		if err != nil {
			return sendResult{}, err
		}

		if count, last := markerLines(lines, marker); count > seen {
			ended := true
			out := sendResult{Ended: &ended, Line: strings.TrimSpace(lines[last])}
			out.Output, out.Truncated = tail(strings.Join(lines[:last], "\n"), tailLines)

			return out, nil
		}

		left := time.Until(deadline)
		if left <= 0 {
			ended := false
			out := sendResult{Ended: &ended}
			out.Output, out.Truncated = tail(strings.Join(lines, "\n"), tailLines)

			return out, nil
		}

		select {
		case <-ctx.Done():
			return sendResult{}, ctx.Err()
		case <-time.After(min(delay, left)):
		}

		delay = min(2*delay, maxPoll)
	}
}

func (t *tools) screen(ctx context.Context, addr string) ([]string, error) {
	res, err := t.hc.Read(ctx, addr, 0)
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.ReplaceAll(res.Text, "\r", ""), "\n"), nil
}

// markerLines counts the lines starting with marker and returns the index of the last one.
func markerLines(lines []string, marker string) (int, int) {
	count, last := 0, -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), marker) {
			count++
			last = i
		}
	}

	return count, last
}
