package config

import (
	"path"
	"strings"
)

// IsAbs reports whether p is an absolute path in the Windows or the POSIX form,
// judged from p itself because the OS of a remote machine is not known.
func IsAbs(p string) bool {
	_, ok := absDir(p)
	return ok
}

// DeniedBy returns the first deny_paths pattern that file matches, or "" when none does.
// file must satisfy IsAbs.
func (p Policy) DeniedBy(file string) string {
	f, ok := absDir(file)
	if !ok {
		return ""
	}

	name := strings.Split(f.path, "/")
	for _, pattern := range p.DenyPaths {
		if parts := patternParts(pattern, f.windows); parts != nil && matchParts(parts, name) {
			return pattern
		}
	}

	return ""
}

// patternParts splits pattern for a path of the given form.
// A relative pattern matches at any depth; an absolute pattern of the other form returns nil.
func patternParts(pattern string, windows bool) []string {
	if d, ok := absDir(pattern); ok {
		if d.windows != windows {
			return nil
		}

		return strings.Split(d.path, "/")
	}

	if windows {
		pattern = strings.ToLower(pattern)
	}

	return strings.Split("**/"+pattern, "/")
}

// matchParts matches path elements one by one; "**" stands for any number of them.
func matchParts(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if matchParts(pat[1:], name[i:]) {
					return true
				}
			}

			return false
		}

		if len(name) == 0 {
			return false
		}

		if ok, _ := path.Match(pat[0], name[0]); !ok {
			return false
		}

		pat, name = pat[1:], name[1:]
	}

	return len(name) == 0
}
