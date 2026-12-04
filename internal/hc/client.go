// Package hc talks to herdr-core through `hc connect`, one process per call.
package hc

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// Generation is the hc protocol generation this server speaks.
const Generation = 1

// ErrGeneration is returned when hc speaks another protocol generation.
var ErrGeneration = errors.New("unsupported hc protocol generation")

const (
	helloID   = 1
	requestID = 2
)

var helloParams = map[string]int{"generation": Generation}

// Client runs `hc connect`. A connection answers its requests one at a time,
// so every call gets its own process and a long wait never blocks other calls.
type Client struct {
	bin  string
	args []string
}

// New returns a client that runs bin with any leading args before "connect".
func New(bin string, args ...string) *Client {
	return &Client{bin: bin, args: slices.Clone(args)}
}

// Error is an error answer from hc.
type Error struct {
	Code    int
	Message string
	Kind    string
	Hint    string
}

func (e *Error) Error() string {
	if e.Kind == "" {
		return "hc: " + e.Message
	}

	return fmt.Sprintf("hc: %s (%s)", e.Message, e.Kind)
}

// HelloResult is what hc reports about itself in the handshake.
type HelloResult struct {
	Generation int    `json:"generation"`
	Version    string `json:"version"`
	Core       struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"core"`
}

type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type response struct {
	ID     *int            `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Kind string `json:"kind"`
			Hint string `json:"hint"`
		} `json:"data"`
	} `json:"error"`
}

func (r *response) err() error {
	if r.Error == nil {
		return nil
	}

	return &Error{
		Code:    r.Error.Code,
		Message: r.Error.Message,
		Kind:    r.Error.Data.Kind,
		Hint:    r.Error.Data.Hint,
	}
}

// Hello performs the handshake alone and returns what hc reports.
func (c *Client) Hello(ctx context.Context) (HelloResult, error) {
	var out HelloResult
	err := c.Call(ctx, "hello", helloParams, &out)
	return out, err
}

// Call sends one request after the handshake and decodes its result into result,
// which may be nil.
func (c *Client) Call(ctx context.Context, method string, params, result any) error {
	if params == nil {
		params = struct{}{}
	}

	args := append(slices.Clone(c.args), "connect")
	cmd := exec.CommandContext(ctx, c.bin, args...)
	cmd.WaitDelay = 2 * time.Second
	stderr := &limitedBuffer{max: 4096}
	cmd.Stderr = stderr
	configure(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", c.bin, err)
	}

	// stdin stays open until the answer arrives: hc connect ends without answering once its input closes.
	enc := json.NewEncoder(stdin)
	readErr := enc.Encode(request{"2.0", helloID, "hello", helloParams})
	if readErr == nil {
		readErr = enc.Encode(request{"2.0", requestID, method, params})
	}
	if readErr == nil {
		readErr = read(bufio.NewReader(stdout), result)
	}

	stdin.Close()
	waitErr := cmd.Wait()

	switch {
	case readErr == nil:
		if waitErr != nil {
			fmt.Fprintf(os.Stderr, "hc-mcp: hc connect for %s exited abnormally after answering: %v\n", method, waitErr)
		}
		return nil
	case ctx.Err() != nil:
		return fmt.Errorf("hc %s: %w", method, ctx.Err())
	case errors.Is(readErr, io.EOF) || errors.Is(readErr, os.ErrClosed):
		return fmt.Errorf("hc connect exited before answering %s: %s", method, strings.TrimSpace(stderr.String()))
	default:
		return readErr
	}
}

func read(r *bufio.Reader, result any) error {
	for {
		line, err := r.ReadBytes('\n')
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			var resp response
			if json.Unmarshal(trimmed, &resp) == nil && resp.ID != nil {
				switch *resp.ID {
				case helloID:
					if e := resp.err(); e != nil {
						return e
					}

					var h HelloResult
					if e := json.Unmarshal(resp.Result, &h); e != nil {
						return fmt.Errorf("hc hello: %w", e)
					}

					if h.Generation != Generation {
						return fmt.Errorf("%w: hc %s speaks %d, want %d", ErrGeneration, h.Version, h.Generation, Generation)
					}

				case requestID:
					if e := resp.err(); e != nil {
						return e
					}

					if result == nil {
						return nil
					}

					return json.Unmarshal(resp.Result, result)
				}
			}
		}

		if err != nil {
			return err
		}
	}
}

// limitedBuffer keeps the first max bytes: enough to explain a failure
// without letting a chatty process grow memory.
type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.max - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(len(p), room)])
	}

	return len(p), nil
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}
