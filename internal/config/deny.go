package config

import (
	"path"
	"regexp"
	"strings"
)

var (
	// shortName matches the 8.3 names that Windows gives long ones, such as SSH~1 for .ssh.
	shortName = regexp.MustCompile(`^[^.]{1,6}~[0-9]{1,6}(\.[^.]{1,3})?$`)
	// devicePrefix matches what may stand before a drive, as in \\?\C:\.
	devicePrefix = regexp.MustCompile(`^/(?:\?/)?([a-z]:)`)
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

	written, opened := strings.Split(f.path, "/"), openedParts(file)
	for _, pattern := range p.DenyPaths {
		if parts := patternParts(pattern, f.windows); parts != nil && matchParts(parts, written) {
			return pattern
		}

		parts := foldedParts(pattern)
		// Windows takes a path without a drive as one on the current drive, whichever that is.
		if matchParts(parts, opened) || (opened[0] == "" && matchParts(parts[1:], opened[1:])) {
			return pattern
		}
	}

	return ""
}

// ShortName returns the first element of file that looks like an 8.3 name, or "" when none does.
// Such a name hides the real one from every check, and only the machine itself could tell what it stands for.
func ShortName(file string) string {
	for _, part := range openedParts(file) {
		if shortName.MatchString(part) {
			return part
		}
	}

	return ""
}

// CoreDocs reports whether file is the one where a herdr-core keeps its documents, the activity log among them.
func CoreDocs(file string) bool {
	parts := openedParts(file)
	n := len(parts)

	return n >= 3 && parts[n-1] == "docs.json" && parts[n-3] == "herdr-core"
}

// openedParts splits file into the names a machine may open for it. Windows also takes \ as a separator and
// ignores a stream suffix and trailing dots and spaces; Windows and macOS ignore case.
// The OS of a remote machine is not known, so this holds for every path.
func openedParts(file string) []string {
	file = path.Clean(foldCase(strings.ReplaceAll(file, `\`, "/")))
	parts := strings.Split(devicePrefix.ReplaceAllString(file, "$1"), "/")

	for i, part := range parts[1:] {
		part, _, _ = strings.Cut(part, ":")
		parts[i+1] = strings.TrimRight(part, ". ")
	}

	return parts
}

// foldedParts splits pattern for a comparison with openedParts. A relative pattern matches at any depth.
func foldedParts(pattern string) []string {
	if d, ok := absDir(pattern); ok {
		return strings.Split(foldCase(d.path), "/")
	}

	return strings.Split("**/"+foldCase(pattern), "/")
}

// foldCase also unites letters such as s and ſ, which lower case alone keeps apart.
func foldCase(s string) string {
	return strings.ToLower(strings.ToUpper(s))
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
