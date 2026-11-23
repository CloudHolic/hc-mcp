package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// cache is the answer of the last check, shared by every hc-mcp process of this user.
type cache struct {
	CheckedAt time.Time `json:"checked_at"`
	Stable    string    `json:"stable"`
	Any       string    `json:"any"`
}

// readCache returns the zero cache, which knows no release, when the file does not exist.
func readCache(path string) (cache, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cache{}, nil
	}
	if err != nil {
		return cache{}, err
	}

	var c cache
	if err := json.Unmarshal(data, &c); err != nil {
		return cache{}, fmt.Errorf("%s: %w", path, err)
	}

	return c, nil
}

// writeCache replaces the file in one step, since other hc-mcp processes may read or write it at the same time.
func writeCache(path string, c cache) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "update-*.json")
	if err != nil {
		return err
	}

	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}

	return nil
}
