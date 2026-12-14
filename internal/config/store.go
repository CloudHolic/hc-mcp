package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sync"
)

// ErrInvalid marks a configuration file that failed to reload after startup, or invalid settings on a machine.
var ErrInvalid = errors.New("invalid config")

// Store holds the configuration in effect and reloads it when the file is edited or replaced.
type Store struct {
	path     string
	explicit bool

	mu   sync.Mutex
	seen os.FileInfo // nil while the file is absent
	good *Config
}

// Open loads path once. A missing file is an error when the path was given explicitly,
// and means Default otherwise.
func Open(path string, explicit bool) (*Store, error) {
	s := &Store{path: path, explicit: explicit}
	info, _, cfg, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	s.seen, s.good = info, cfg
	return s, nil
}

// Current returns the configuration in effect, reloading the file first when it changed.
// If the reload fails, the error wraps ErrInvalid and the result is the last good configuration
// under keep_last, or nil under deny_all.
func (s *Store) Current() (*Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	info, err := os.Stat(s.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		info = nil
	case err != nil:
		return s.reject(nil, err)
	}

	if same(s.seen, info) {
		return s.good, nil
	}

	info, data, cfg, err := s.load()
	if err != nil {
		return s.reject(data, err)
	}

	s.seen, s.good = info, cfg
	return cfg, nil
}

// LastGood returns the last configuration that loaded successfully, whatever on_invalid says.
// It is never nil once Open has succeeded.
func (s *Store) LastGood() *Config {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.good
}

func (s *Store) load() (os.FileInfo, []byte, *Config, error) {
	f, err := os.Open(s.path)
	if errors.Is(err, fs.ErrNotExist) && !s.explicit {
		return nil, nil, Default(), nil
	}
	if err != nil {
		return nil, nil, nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, nil, nil, err
	}

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, nil, nil, err
	}

	cfg, err := Parse(data)
	return info, data, cfg, err
}

// reject leaves the last good state untouched so that the broken file is re-examined
// on every call until it is fixed.
func (s *Store) reject(data []byte, cause error) (*Config, error) {
	err := fmt.Errorf("%w: %s: %w", ErrInvalid, s.path, cause)
	if keepLast(data) {
		return s.good, err
	}

	return nil, err
}

// keepLast reads config.on_invalid from a file that failed to load.
// Anything unreadable counts as deny_all.
func keepLast(data []byte) bool {
	var probe struct {
		Config struct {
			OnInvalid string `json:"on_invalid"`
		} `json:"config"`
	}

	if json.Unmarshal(bytes.TrimPrefix(data, utf8BOM), &probe) != nil {
		return false
	}

	return probe.Config.OnInvalid == "keep_last"
}

// same compares identity as well as time and size, because a file replaced by rename
// can carry the same modification time and size.
func same(a, b os.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return os.SameFile(a, b) && a.ModTime().Equal(b.ModTime()) && a.Size() == b.Size()
}
