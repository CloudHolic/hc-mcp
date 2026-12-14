package hc

import (
	"context"
	"encoding/json"
)

// DocGet reads a document on the core of machine on, or on this core when on is empty.
// A document never written, or deleted, reads as null.
func (c *Client) DocGet(ctx context.Context, on, name string) (json.RawMessage, uint64, error) {
	params := struct {
		On   string `json:"on,omitempty"`
		Name string `json:"name"`
	}{on, name}

	var out struct {
		Value   json.RawMessage `json:"value"`
		Version uint64          `json:"version"`
	}
	err := c.Call(ctx, "doc.get", params, &out)

	return out.Value, out.Version, err
}

// DocSet writes a document on the core of machine on, or on this core when on is empty,
// if it is still at version, and returns its new version.
// A stale version fails with the kind "conflict".
func (c *Client) DocSet(ctx context.Context, on, name string, value any, version uint64) (uint64, error) {
	params := struct {
		On      string `json:"on,omitempty"`
		Name    string `json:"name"`
		Value   any    `json:"value"`
		Version uint64 `json:"version"`
	}{on, name, value, version}

	var out struct {
		Version uint64 `json:"version"`
	}
	err := c.Call(ctx, "doc.set", params, &out)

	return out.Version, err
}
