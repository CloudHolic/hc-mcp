package activity

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"
)

// DirName is the folder, inside the hc-mcp configuration directory, that holds the archive files.
const DirName = "logs"

const dateLayout = "2006-01-02"

// archiveName matches the files this package writes, and only those are ever deleted.
var archiveName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:\.([1-9]\d{0,8}))?\.jsonl$`)

// Clear deletes every archive file in dir and reports how many it removed. It keeps going past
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
		if !archiveName.MatchString(it.Name()) || !it.Type().IsRegular() {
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

// appendLine adds line to the newest archive file of day. When the line would push a non-empty file
// past maxBytes it starts the next numbered file. The choice is made from the folder every time,
// so several servers on one machine can share it.
func appendLine(dir string, maxBytes int, day string, line []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	items, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	last := 0
	for _, it := range items {
		m := archiveName.FindStringSubmatch(it.Name())
		if m == nil || m[1] != day || m[2] == "" {
			continue
		}

		n, err := strconv.Atoi(m[2])
		if err != nil {
			return err
		}

		last = max(last, n)
	}

	path := filepath.Join(dir, archiveFile(day, last))
	info, err := os.Stat(path)
	switch {
	case err == nil:
		if info.Size() > 0 && info.Size()+int64(len(line))+1 > int64(maxBytes) {
			path = filepath.Join(dir, archiveFile(day, last+1))
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	_, werr := f.Write(slices.Concat(line, []byte{'\n'}))
	return errors.Join(werr, f.Close())
}

func archiveFile(day string, n int) string {
	if n == 0 {
		return day + ".jsonl"
	}

	return day + "." + strconv.Itoa(n) + ".jsonl"
}

// prune deletes the archive files dated more than days days before now.
func prune(dir string, days int, now time.Time) error {
	items, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	cutoff := now.AddDate(0, 0, -days).Format(dateLayout)

	var errs []error
	for _, it := range items {
		m := archiveName.FindStringSubmatch(it.Name())
		if m == nil || !it.Type().IsRegular() || m[1] >= cutoff {
			continue
		}

		if err := os.Remove(filepath.Join(dir, it.Name())); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
