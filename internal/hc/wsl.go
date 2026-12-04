package hc

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// WSL describes the herdr-core inside a Windows Subsystem for Linux distribution.
type WSL struct {
	Bin    string
	Distro string
	HC     string
	Home   string
}

const resolveWSLScript = `
p="$1"
case "$p" in
  */*)
    case "$p" in
      "~/"*) p="$HOME/${p#~/}" ;;
      "~") p="$HOME" ;;
    esac
    [ -x "$p" ] || p=""
    ;;
  *)
    p=$(command -v "$p" 2>/dev/null || true)
    if [ -z "$p" ]; then
      for d in "$HOME/.local/bin" "$HOME/.cargo/bin" /home/linuxbrew/.linuxbrew/bin "$HOME/.local/share/mise/shims" "$HOME/.nix-profile/bin" /usr/local/bin; do
        if [ -x "$d/$1" ]; then p="$d/$1"; break; fi
      done
    fi
    ;;
esac
printf '__HC_MCP_HC__=%s\n__HC_MCP_HOME__=%s\n' "$p" "$HOME"
`

const winPathWSLScript = `
p=$(readlink -m -- "$1" 2>/dev/null) || {
  cur=$1
  rest=""
  while [ ! -e "$cur" ]; do
    if [ -L "$cur" ]; then
      cur=$(readlink -f -- "$cur" 2>/dev/null || printf '%s' "$cur")
      break
    fi
    parent=$(dirname -- "$cur")
    [ "$parent" = "$cur" ] && break
    base=$(basename -- "$cur")
    rest="${base}${rest:+/$rest}"
    cur=$parent
  done
  real=$(readlink -f -- "$cur" 2>/dev/null || printf '%s' "$cur")
  p="${real%/}${rest:+/$rest}"
}
wslpath -w -- "$p"
`

// ResolveWSL locates hc and the user's Linux home inside distro.
func ResolveWSL(ctx context.Context, distro, hcName string) (WSL, error) {
	wslBin, err := exec.LookPath("wsl.exe")
	if err != nil {
		return WSL{}, fmt.Errorf("herdr-app uses WSL (%s), but wsl.exe was not found: %w", distro, err)
	}

	out, err := runWSL(ctx, wslBin, distro, "sh", "-lc", resolveWSLScript, "_", hcName)
	if err != nil {
		return WSL{}, fmt.Errorf("probe WSL distro %q: %w", distro, err)
	}

	var hcPath, home string
	for line := range strings.SplitSeq(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if v, ok := strings.CutPrefix(line, "__HC_MCP_HC__="); ok {
			hcPath = v
		} else if v, ok := strings.CutPrefix(line, "__HC_MCP_HOME__="); ok {
			home = v
		}
	}

	if home == "" || !strings.HasPrefix(home, "/") {
		return WSL{}, fmt.Errorf("cannot determine Linux home directory in WSL distro %q", distro)
	}
	if hcPath == "" {
		return WSL{}, fmt.Errorf("hc (%q) not found in WSL distro %q; install hc there or pass its path with --hc", hcName, distro)
	}

	return WSL{Bin: wslBin, Distro: distro, HC: hcPath, Home: home}, nil
}

// Client returns an hc Client that connects directly to this WSL distribution's core.
func (w WSL) Client() *Client {
	return New(w.Bin, "-d", w.Distro, "--cd", "~", "-e", w.HC)
}

// WindowsPath resolves symlinks in linuxPath inside WSL and returns the corresponding
// Windows path, or "" when the path stays inside WSL's own Linux filesystem.
func (w WSL) WindowsPath(ctx context.Context, linuxPath string) (string, error) {
	out, err := runWSL(ctx, w.Bin, w.Distro, "sh", "-c", winPathWSLScript, "_", linuxPath)
	if err != nil {
		return "", fmt.Errorf("resolve WSL path %q: %w", linuxPath, err)
	}

	win := strings.TrimSpace(out)
	if win == "" {
		return "", fmt.Errorf("resolve WSL path %q: empty result", linuxPath)
	}

	lower := strings.ToLower(win)
	if strings.HasPrefix(lower, `\\wsl.localhost\`) || strings.HasPrefix(lower, `\\wsl$\`) {
		return "", nil
	}

	return win, nil
}

func runWSL(ctx context.Context, wslBin, distro string, args ...string) (string, error) {
	full := make([]string, 0, 5+len(args))
	full = append(full, "-d", distro, "--cd", "~", "-e")
	full = append(full, args...)

	cmd := exec.CommandContext(ctx, wslBin, full...)
	configure(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := cleanWSLOutput(stderr.String())
		if msg == "" {
			msg = cleanWSLOutput(stdout.String())
		}
		if msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}

	return stdout.String(), nil
}

// cleanWSLOutput strips NUL bytes in case an older wsl.exe emits UTF-16LE errors.
func cleanWSLOutput(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
}
