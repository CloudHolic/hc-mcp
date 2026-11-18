package hc

import "context"

// FileReadResult is a run of lines from a text file.
// Last is below First when no line was given.
type FileReadResult struct {
	Text  string `json:"text"`
	First int    `json:"first"`
	Last  int    `json:"last"`
	Lines int    `json:"lines"`
}

// FileResult is a file that was written.
type FileResult struct {
	Path  string `json:"path"`
	Bytes int    `json:"bytes"`
}

// Edit replaces Old, which must appear exactly once in the file, with New.
type Edit struct {
	Old string `json:"old"`
	New string `json:"new"`
}

// FileRead reads at most limit lines from line offset, counted from 1.
// A zero offset or limit leaves it to hc: from the start, and all lines.
func (c *Client) FileRead(ctx context.Context, on, path string, offset, limit int) (FileReadResult, error) {
	params := struct {
		On     string `json:"on,omitempty"`
		Path   string `json:"path"`
		Offset int    `json:"offset,omitempty"`
		Limit  int    `json:"limit,omitempty"`
	}{on, path, offset, limit}

	var out FileReadResult
	err := c.Call(ctx, "file.read", params, &out)
	return out, err
}

// FileWrite replaces the whole file with data, creating missing folders.
func (c *Client) FileWrite(ctx context.Context, on, path string, data []byte) (FileResult, error) {
	params := struct {
		On   string `json:"on,omitempty"`
		Path string `json:"path"`
		Data []byte `json:"data"`
	}{on, path, data}

	var out FileResult
	err := c.Call(ctx, "file.write", params, &out)
	return out, err
}

// FileEdit makes all edits to the file, or none of them.
func (c *Client) FileEdit(ctx context.Context, on, path string, edits []Edit) (FileResult, error) {
	params := struct {
		On    string `json:"on,omitempty"`
		Path  string `json:"path"`
		Edits []Edit `json:"edits"`
	}{on, path, edits}

	var out FileResult
	err := c.Call(ctx, "file.edit", params, &out)
	return out, err
}
