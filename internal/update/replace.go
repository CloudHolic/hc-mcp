package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"time"
)

const (
	downloadTimeout = 2 * time.Minute
	binaryLimit     = 256 << 20
	checksumsLimit  = 1 << 20
)

// assetName follows the release's file names, which carry the version.
func assetName(tag string) string {
	name := fmt.Sprintf("hc-mcp_%s_%s_%s", strings.TrimPrefix(tag, "v"), runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	return name
}

func checksumsName(tag string) string {
	return fmt.Sprintf("hc-mcp_%s_checksums.txt", strings.TrimPrefix(tag, "v"))
}

// replace swaps the running executable for the release's one once it matches the release's checksums.
func (u *Updater) replace(ctx context.Context, rel *release) error {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	name := assetName(rel.Tag)
	binURL, sumsURL := rel.url(name), rel.url(checksumsName(rel.Tag))
	if binURL == "" || sumsURL == "" {
		return fmt.Errorf("release %s has no %s with its checksums", rel.Tag, name)
	}

	sums, err := u.get(ctx, sumsURL, false, checksumsLimit)
	if err != nil {
		return err
	}

	want, err := checksum(sums, name)
	if err != nil {
		return err
	}

	bin, err := u.get(ctx, binURL, false, binaryLimit)
	if err != nil {
		return err
	}

	if got := sha256.Sum256(bin); hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("%s does not match its checksum; nothing was replaced", name)
	}

	return swap(u.exe, bin)
}

// checksum finds name in a checksums file, whose lines read "<sha256>  <file name>".
func checksum(sums []byte, name string) (string, error) {
	for line := range strings.Lines(string(sums)) {
		if f := strings.Fields(line); len(f) == 2 && f[1] == name {
			return strings.ToLower(f[0]), nil
		}
	}

	return "", fmt.Errorf("the checksums do not list %s", name)
}

// swap writes the new executable beside the running one and moves it into place.
func swap(exe string, data []byte) error {
	next, old := exe+".new", exe+".old"

	if err := os.WriteFile(next, data, 0o755); err != nil {
		return fmt.Errorf("cannot write beside %s: %w", exe, err)
	}

	if err := os.Rename(exe, old); err != nil {
		return errors.Join(fmt.Errorf("cannot move %s aside: %w", exe, err), os.Remove(next))
	}

	if err := os.Rename(next, exe); err != nil {
		return errors.Join(fmt.Errorf("cannot put the new executable in place: %w", err), os.Rename(old, exe))
	}

	return nil
}

// Cleanup removes the executable an earlier update moved aside.
func Cleanup(exe string) error {
	if err := os.Remove(exe + ".old"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}
