package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

var (
	docName    = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`)
	terminalID = regexp.MustCompile(`^t[1-9][0-9a-z]*$`)
	namePrefix = regexp.MustCompile(`^[a-z0-9_-]{0,16}$`)
	toolPrefix = regexp.MustCompile(`^[A-Za-z0-9_-]{0,16}$`)
	ownerValue = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// Parse decodes a configuration file over Default and validates the result.
// Unknown keys are errors so that a mistyped switch never silently keeps its default.
func Parse(data []byte) (*Config, error) {
	c := Default()

	if err := decode(bytes.TrimPrefix(data, utf8BOM), c); err != nil {
		return nil, err
	}

	c.DeviceName = strings.TrimSpace(c.DeviceName)
	if err := validate(c); err != nil {
		return nil, err
	}

	loc, err := location(c.TimeZone)
	if err != nil {
		return nil, err
	}

	c.loc = loc
	return c, nil
}

// ParseOverride decodes and validates the settings that a machine keeps for itself.
// null stands for none. Unknown keys are errors, as in Parse.
func ParseOverride(data []byte) (MachineOverride, error) {
	var o MachineOverride
	if err := decode(data, &o); err != nil {
		return MachineOverride{}, err
	}

	if err := validateOverride("settings", o); err != nil {
		return MachineOverride{}, err
	}

	return o, nil
}

func decode(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after the top-level object")
	}

	return nil
}

func validate(c *Config) error {
	checks := []error{
		matches("owner", c.Owner, ownerValue),
		matches("name_prefix", c.NamePrefix, namePrefix),
		notBlank("space_name", c.SpaceName),
		deviceName(c.DeviceName),
		oneOf("tools.expose", c.Tools.Expose, "allowed", "all"),
		matches("tools.prefix", c.Tools.Prefix, toolPrefix),
		oneOf("config.on_invalid", c.Config.OnInvalid, "deny_all", "keep_last"),
		atLeast("run.wait_seconds", c.Run.WaitSeconds, 1),
		atLeast("run.tail_lines", c.Run.TailLines, 0),
		oneOf("run.prefer", c.Run.Prefer, "new", "reuse"),
		atLeast("run.keep_finished", c.Run.KeepFinished, 0),
		oneOf("run.on_name_conflict", c.Run.OnNameConflict, "suffix", "error"),
		atLeast("wait.default_seconds", c.Wait.DefaultSeconds, 1),
		atLeast("read.default_lines", c.Read.DefaultLines, 0),
		atLeast("file_read.default_lines", c.FileRead.DefaultLines, 1),
		logDoc(c.Log.Doc),
		atLeast("log.size", c.Log.Size, 1),
		atLeast("log.summary_chars", c.Log.SummaryChars, 1),
		oneOf("log.on_failure", c.Log.OnFailure, "warn", "deny"),
		machineNames("machines.allow", c.Machines.Allow),
		oneOf("defaults.cwd_roots_empty", c.Defaults.CwdRootsEmpty, "allow", "deny"),
		absoluteDirs("defaults.cwd_roots", c.Defaults.CwdRoots),
		denyPatterns("defaults.deny_paths", c.Defaults.DenyPaths),
		between("defaults.exec_timeout_seconds", c.Defaults.ExecTimeoutSeconds, 1, 600),
		validateOverride("local_machine", c.LocalMachine),
	}

	for _, name := range slices.Sorted(maps.Keys(c.PerMachine)) {
		if name == "" {
			checks = append(checks, errors.New("per_machine: machine name must not be empty"))
			continue
		}

		checks = append(checks, validateOverride("per_machine."+name, c.PerMachine[name]))
	}

	for _, err := range checks {
		if err != nil {
			return err
		}
	}

	return nil
}

func validateOverride(key string, o MachineOverride) error {
	if o.CwdRootsEmpty != nil {
		if err := oneOf(key+".cwd_roots_empty", *o.CwdRootsEmpty, "allow", "deny"); err != nil {
			return err
		}
	}

	if o.CwdRoots != nil {
		if err := absoluteDirs(key+".cwd_roots", *o.CwdRoots); err != nil {
			return err
		}
	}

	if o.DenyPaths != nil {
		if err := denyPatterns(key+".deny_paths", *o.DenyPaths); err != nil {
			return err
		}
	}

	if o.ExecTimeoutSeconds != nil {
		return between(key+".exec_timeout_seconds", *o.ExecTimeoutSeconds, 1, 600)
	}

	return nil
}

func deviceName(v string) error {
	if utf8.RuneCountInString(v) > 64 {
		return errors.New("device_name: must be at most 64 characters")
	}

	if strings.ContainsFunc(v, unicode.IsControl) {
		return fmt.Errorf("device_name: %q has a control character", v)
	}

	return nil
}

func logDoc(v string) error {
	if err := matches("log.doc", v, docName); err != nil {
		return err
	}

	if terminalID.MatchString(v) {
		return fmt.Errorf("log.doc: %q is shaped like a terminal id", v)
	}

	return nil
}

func machineNames(key string, names []string) error {
	seen := make(map[string]bool, len(names))

	for _, n := range names {
		if n == "" {
			return fmt.Errorf("%s: machine name must not be empty", key)
		}

		if seen[n] {
			return fmt.Errorf("%s: %q is listed twice", key, n)
		}

		seen[n] = true
	}

	return nil
}

func absoluteDirs(key string, roots []string) error {
	for _, r := range roots {
		if _, ok := absDir(r); !ok {
			return fmt.Errorf("%s: %q is not an absolute path", key, r)
		}
	}

	return nil
}

func denyPatterns(key string, patterns []string) error {
	for _, p := range patterns {
		if strings.Contains(p, `\`) {
			return fmt.Errorf("%s: %q: use / to separate path elements", key, p)
		}

		parts := strings.Split(p, "/")
		for i, part := range parts {
			if part == "" && (i > 0 || len(parts) == 1) {
				return fmt.Errorf("%s: %q has an empty path element", key, p)
			}

			if _, err := path.Match(part, ""); err != nil {
				return fmt.Errorf("%s: %q: %w", key, p, err)
			}
		}
	}

	return nil
}

func oneOf(key, v string, allowed ...string) error {
	if slices.Contains(allowed, v) {
		return nil
	}

	return fmt.Errorf("%s: must be one of %q, got %q", key, allowed, v)
}

func matches(key, v string, re *regexp.Regexp) error {
	if re.MatchString(v) {
		return nil
	}

	return fmt.Errorf("%s: %q must match %s", key, v, re)
}

func notBlank(key, v string) error {
	if strings.TrimSpace(v) != "" {
		return nil
	}

	return fmt.Errorf("%s: must not be blank", key)
}

func atLeast(key string, v, low int) error {
	if v >= low {
		return nil
	}

	return fmt.Errorf("%s: must be at least %d, got %d", key, low, v)
}

func between(key string, v, low, high int) error {
	if v >= low && v <= high {
		return nil
	}

	return fmt.Errorf("%s: must be between %d and %d, got %d", key, low, high, v)
}

func location(name string) (*time.Location, error) {
	if name == "" {
		return nil, errors.New("time_zone: must not be empty")
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("time_zone: %w", err)
	}

	return loc, nil
}
