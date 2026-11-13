package config

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

var windowsAbs = regexp.MustCompile(`^([A-Za-z]:[\\/]|\\\\)`)

// CheckCwd reports whether cwd_roots allow running in cwd.
func (p Policy) CheckCwd(cwd string) error {
	if len(p.CwdRoots) == 0 {
		if p.CwdRootsEmpty == "deny" {
			return errors.New(`cwd_roots is empty and cwd_roots_empty is "deny"`)
		}

		return nil
	}

	if cwd == "" {
		return errors.New("cwd is required when cwd_roots is set")
	}

	d, ok := absDir(cwd)
	if !ok {
		return fmt.Errorf("cwd %q is not an absolute path", cwd)
	}

	for _, root := range p.CwdRoots {
		if r, ok := absDir(root); ok && d.within(r) {
			return nil
		}
	}

	return fmt.Errorf("cwd %q is outside cwd_roots %q", cwd, p.CwdRoots)
}

// dir is a lexically cleaned absolute path. Its style comes from the path itself,
// because the OS of a remote machine is not known.
type dir struct {
	path    string
	windows bool
}

func absDir(p string) (dir, bool) {
	if windowsAbs.MatchString(p) {
		return dir{strings.ToLower(path.Clean(strings.ReplaceAll(p, `\`, "/"))), true}, true
	}

	if path.IsAbs(p) {
		return dir{path.Clean(p), false}, true
	}

	return dir{}, false
}

func (d dir) within(root dir) bool {
	if d.windows != root.windows {
		return false
	}

	if d.path == root.path {
		return true
	}

	prefix := root.path
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	return strings.HasPrefix(d.path, prefix)
}
