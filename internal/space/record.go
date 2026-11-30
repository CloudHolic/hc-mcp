package space

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// record is the space hc-mcp made for one machine and its mod tab, in the IDs herdr-app uses.
type record struct {
	Space string `json:"space"`
	Tab   string `json:"tab"`
}

// readRecords returns no records when the file is missing or broken:
// hc-mcp then makes the spaces again and rewrites the file.
func readRecords(path string) map[string]record {
	recs := map[string]record{}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return recs
	}
	if err == nil {
		err = json.Unmarshal(data, &recs)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "hc-mcp: %s: %v; making spaces again\n", path, err)
		return map[string]record{}
	}

	return recs
}

// writeRecords replaces the file in one step, since other hc-mcp processes may read it at the same time.
func writeRecords(path string, recs map[string]record) error {
	data, err := json.Marshal(recs)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "spaces-*.json")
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
