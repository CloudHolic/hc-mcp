package main

import (
	"errors"
	"os"
	"path/filepath"

	hcmcp "github.com/CloudHolic/hc-mcp"
)

// writeModPrompt keeps the copy in dir equal to the prompt of this version,
// since the prompt describes this version's settings and log, even when the user edited the copy.
func writeModPrompt(dir string) error {
	path := filepath.Join(dir, "MOD_PROMPT.md")
	if cur, err := os.ReadFile(path); err == nil && string(cur) == hcmcp.ModPrompt {
		return nil
	}

	f, err := os.CreateTemp(dir, "MOD_PROMPT-*.md")
	if err != nil {
		return err
	}

	_, err = f.WriteString(hcmcp.ModPrompt)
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
