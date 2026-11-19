package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrProtected marks a path that leads to this server's own files.
var ErrProtected = errors.New("hc-mcp's own files are never reachable through file tools")

// Guard keeps the file tools away from this server's own files on the local machine:
// the directory Dir, the configuration file File and the running executable Exe, all absolute.
type Guard struct {
	Dir  string
	File string
	Exe  string
}

// Check returns ErrProtected when the absolute local path file is Dir, lies inside it, or is File or Exe.
// Paths are compared by identity as well as by spelling, because Windows reaches one file
// through short names, other cases, trailing dots and stream suffixes.
func (g Guard) Check(file string) error {
	if g.spelledInside(file) {
		return ErrProtected
	}

	dir, err := statIfExists(g.Dir)
	if err != nil {
		return err
	}

	conf, err := statIfExists(g.File)
	if err != nil {
		return err
	}

	exe, err := statIfExists(g.Exe)
	if err != nil {
		return err
	}

	for p := filepath.Clean(file); ; p = filepath.Dir(p) {
		info, err := statIfExists(p)
		if err != nil {
			return err
		}

		if info != nil && (sameFile(info, dir) || sameFile(info, conf) || sameFile(info, exe)) {
			return ErrProtected
		}

		if filepath.Dir(p) == p {
			return nil
		}
	}
}

func (g Guard) spelledInside(file string) bool {
	f := fold(filepath.Clean(file))
	dir := fold(filepath.Clean(g.Dir))

	return f == dir || strings.HasPrefix(f, dir+string(filepath.Separator)) || f == fold(filepath.Clean(g.File)) || f == fold(filepath.Clean(g.Exe))
}

// fold follows the default file systems of Windows and macOS, which ignore case.
func fold(p string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(p)
	}

	return p
}

// statIfExists returns a nil FileInfo and no error for a path that does not exist.
func statIfExists(p string) (os.FileInfo, error) {
	info, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return info, err
}

func sameFile(a, b os.FileInfo) bool {
	return b != nil && os.SameFile(a, b)
}
