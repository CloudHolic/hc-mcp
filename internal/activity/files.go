package activity

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

// DirName is the folder, inside the hc-mcp configuration directory, where version 0.1.0 kept log files.
const DirName = "logs"

// logFile matches the names those files have, and only such files are ever deleted.
var logFile = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(\.[1-9]\d{0,8})?\.jsonl$`)

// Clear deletes every log file in dir and reports how many it removed. It keeps going past
// files it cannot delete and returns their errors together.
func Clear(dir string) (int, error) {
	items, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	n := 0
	var errs []error
	for _, it := range items {
		if !logFile.MatchString(it.Name()) || !it.Type().IsRegular() {
			continue
		}

		if err := os.Remove(filepath.Join(dir, it.Name())); err != nil {
			errs = append(errs, err)
			continue
		}

		n++
	}

	return n, errors.Join(errs...)
}
