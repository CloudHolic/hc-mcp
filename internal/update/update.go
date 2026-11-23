// Package update finds newer releases of hc-mcp and replaces a standalone installation with one.
package update

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	repo = "CloudHolic/hc-mcp"

	// checkEvery is how old the cached answer may be before Refresh asks again.
	checkEvery = 24 * time.Hour
)

// Status is what is known about the newest release.
type Status struct {
	Version string
	// Latest is empty when no release is known.
	Latest string
	Newer  bool
	// HowTo is set when Newer: the command to run, or what to install.
	HowTo string
}

// Result is the outcome of Apply.
type Result struct {
	Status
	Replaced bool
}

// Updater checks for and applies updates of the running executable.
type Updater struct {
	exe     string
	version string
	method  Method
	cache   string
	client  *http.Client
}

// New describes the executable at exe, whose version came from the module information when module is set.
// The answer of the last check is kept in dir.
func New(exe, version string, module bool, dir string) *Updater {
	if !strings.HasPrefix(version, "v") && semver.IsValid("v"+version) {
		version = "v" + version
	}

	return &Updater{
		exe:     exe,
		version: version,
		method:  detect(exe, module),
		cache:   filepath.Join(dir, "update.json"),
		client:  &http.Client{},
	}
}

// Version returns the running version.
func (u *Updater) Version() string {
	return u.version
}

// Method returns how the running executable was installed.
func (u *Updater) Method() Method {
	return u.method
}

// Known reports the answer of the last check without asking GitHub.
// Without a cache nothing is known; a broken cache is reported and knows nothing either.
func (u *Updater) Known() (Status, error) {
	c, err := readCache(u.cache)
	return u.status(c), err
}

// Refresh asks GitHub again when the last answer is missing or older than a day.
func (u *Updater) Refresh(ctx context.Context) error {
	if c, err := readCache(u.cache); err == nil && time.Since(c.CheckedAt) < checkEvery {
		return nil
	}

	_, _, err := u.check(ctx)
	return err
}

// Check asks GitHub for the newest release.
func (u *Updater) Check(ctx context.Context) (Status, error) {
	s, _, err := u.check(ctx)
	return s, err
}

// Apply checks, and replaces a standalone installation when a newer release exists.
// Other installations are left to their package manager, which Status.HowTo names.
func (u *Updater) Apply(ctx context.Context) (Result, error) {
	s, rel, err := u.check(ctx)
	if err != nil {
		return Result{}, err
	}

	if !s.Newer || u.method != standalone {
		return Result{Status: s}, nil
	}

	if err := u.replace(ctx, rel); err != nil {
		return Result{}, err
	}

	return Result{Status: s, Replaced: true}, nil
}

func (u *Updater) check(ctx context.Context) (Status, *release, error) {
	rs, err := u.releases(ctx)
	if err != nil {
		return Status{}, nil, err
	}

	stable, anyKind := newest(rs)
	c := cache{CheckedAt: time.Now(), Stable: stable.tag(), Any: anyKind.tag()}
	if err := writeCache(u.cache, c); err != nil {
		fmt.Fprintln(os.Stderr, "hc-mcp: update cache:", err)
	}

	if u.followsPrereleases() {
		return u.status(c), anyKind, nil
	}

	return u.status(c), stable, nil
}

func (u *Updater) status(c cache) Status {
	s := Status{Version: u.version, Latest: c.Stable}
	if u.followsPrereleases() {
		s.Latest = c.Any
	}

	if s.Latest != "" && semver.IsValid(u.version) && semver.Compare(s.Latest, u.version) > 0 {
		s.Newer, s.HowTo = true, u.howTo(s.Latest)
	}

	return s
}

// followsPrereleases lets a release candidate be replaced by the next one before the full release exists.
func (u *Updater) followsPrereleases() bool {
	return semver.Prerelease(u.version) != ""
}
