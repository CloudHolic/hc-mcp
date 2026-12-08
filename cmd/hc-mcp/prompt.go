package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	hcmcp "github.com/CloudHolic/hc-mcp"
)

// writeModPrompt keeps the copy in dir equal to the prompt of this version,
// since the prompt describes this version's settings and log, even when the user edited the copy.
func writeModPrompt(dir string) error {
	return writeFileIfChanged(filepath.Join(dir, "MOD_PROMPT.md"), []byte(hcmcp.ModPrompt), "MOD_PROMPT-*.md")
}

// writeExecutable records where this binary lives, so that the monitor mod can run its subcommands.
func writeExecutable(dir, exe string) error {
	return writeFileIfChanged(filepath.Join(dir, "executable"), []byte(exe), "executable-*")
}

// writeLocales syncs the bundled locale files under dir/locales without removing or modifying
// extra locale files added by the user.
func writeLocales(dir string) error {
	localesDir := filepath.Join(dir, "locales")
	if err := os.MkdirAll(localesDir, 0o700); err != nil {
		return err
	}

	entries, err := fs.ReadDir(hcmcp.Locales, "locales")
	if err != nil {
		return err
	}

	var errs []error
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		data, err := fs.ReadFile(hcmcp.Locales, "locales/"+name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := writeFileIfChanged(filepath.Join(localesDir, name), data, name+".tmp-*"); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func writeFileIfChanged(path string, data []byte, pattern string) error {
	if cur, err := os.ReadFile(path); err == nil && bytes.Equal(cur, data) {
		return nil
	}

	f, err := os.CreateTemp(filepath.Dir(path), pattern)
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
