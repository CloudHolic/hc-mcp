package herdrapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Settings holds the fields of herdr-app's settings.json that hc-mcp follows.
type Settings struct {
	WSL  string `json:"wsl"`
	Core string `json:"core"`
}

// ReadSettings reads settings.json from herdr-app's home directory.
// A missing file yields empty settings; WSL is only honored on Windows.
func ReadSettings(home string) (Settings, error) {
	path := filepath.Join(home, "settings.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("read %s: %w", path, err)
	}

	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("parse %s: %w", path, err)
	}

	s.WSL = strings.TrimSpace(s.WSL)
	s.Core = strings.TrimSpace(s.Core)
	if runtime.GOOS != "windows" {
		s.WSL = ""
	}

	return s, nil
}
