// Package herdrapp detects the herdr desktop app, which hc-mcp requires.
package herdrapp

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Home returns the app's home directory: HERDR_APP_HOME when set,
// otherwise ~/.config/herdr-app on every OS.
func Home() (string, error) {
	if dir := os.Getenv("HERDR_APP_HOME"); dir != "" {
		return dir, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".config", "herdr-app"), nil
}

// Installed reports whether home exists as a directory.
func Installed(home string) (bool, error) {
	info, err := os.Stat(home)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return info.IsDir(), nil
}
