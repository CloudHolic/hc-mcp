package settings

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

const (
	maxAge      = 30 * time.Second
	readTimeout = 5 * time.Second

	// changedFile tells the servers on this computer that settings were written here.
	changedFile = "settings-changed"
)

// Cache keeps the settings of each machine for a short time, so that not every call has to read them.
type Cache struct {
	client *hc.Client
	dir    string

	mu   sync.Mutex
	kept map[string]kept
	busy map[string]chan struct{} // holds a token while the machine's settings are being read
}

type kept struct {
	override config.MachineOverride
	at       time.Time
	mark     string
}

// NewCache returns an empty cache. dir is the hc-mcp configuration directory, where MarkChanged leaves its mark.
func NewCache(client *hc.Client, dir string) *Cache {
	return &Cache{client: client, dir: dir, kept: map[string]kept{}, busy: map[string]chan struct{}{}}
}

// Get returns the settings of machine, read at most 30 seconds ago and after the last MarkChanged.
// When they cannot be read, it fails instead of returning older ones, which may have allowed more.
func (c *Cache) Get(ctx context.Context, machine string) (config.MachineOverride, error) {
	return c.get(ctx, machine, maxAge)
}

// Fresh is Get without the cache. It still keeps what it read for Get.
func (c *Cache) Fresh(ctx context.Context, machine string) (config.MachineOverride, error) {
	return c.get(ctx, machine, 0)
}

// Known returns what was last read of every machine, however old.
func (c *Cache) Known() map[string]config.MachineOverride {
	c.mu.Lock()
	defer c.mu.Unlock()

	out := make(map[string]config.MachineOverride, len(c.kept))
	for m, k := range c.kept {
		out[m] = k.override
	}

	return out
}

func (c *Cache) get(ctx context.Context, machine string, age time.Duration) (config.MachineOverride, error) {
	busy := c.slot(machine)
	select {
	case busy <- struct{}{}:
		defer func() { <-busy }()
	case <-ctx.Done():
		return config.MachineOverride{}, ctx.Err()
	}

	// Both are taken before the read, so a change made during it counts as later.
	now := time.Now()
	mark, err := c.mark()
	if err != nil {
		return config.MachineOverride{}, err
	}

	c.mu.Lock()
	k, ok := c.kept[machine]
	if ok && k.mark == mark && now.Sub(k.at) < age {
		c.mu.Unlock()
		return k.override, nil
	}
	delete(c.kept, machine)
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	data, _, err := c.client.DocGet(ctx, machine, Doc)
	if err != nil {
		return config.MachineOverride{}, err
	}

	o, err := config.ParseOverride(data)
	if err != nil {
		return config.MachineOverride{}, fmt.Errorf("%w: %s: %w", config.ErrInvalid, Doc, err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.kept[machine] = kept{o, now, mark}
	return o, nil
}

func (c *Cache) slot(machine string) chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.busy[machine] == nil {
		c.busy[machine] = make(chan struct{}, 1)
	}

	return c.busy[machine]
}

func (c *Cache) mark() (string, error) {
	b, err := os.ReadFile(filepath.Join(c.dir, changedFile))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	return string(b), err
}

// MarkChanged makes every server on this computer read the settings again before its next use of them.
func MarkChanged(dir string) error {
	return os.WriteFile(filepath.Join(dir, changedFile), []byte(time.Now().Format(time.RFC3339Nano)), 0o600)
}
