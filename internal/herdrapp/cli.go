package herdrapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrNoWindow means no Herdr window is open, so the app can be neither asked nor changed.
var ErrNoWindow = errors.New("herdr-app isn't open")

// noWindowExit is herdr-app's exit code when it finds no window to talk to.
const noWindowExit = 2

// App runs the herdr-app command line, which talks to the open window.
type App struct {
	bin string
}

// LookApp finds herdr-app on PATH.
func LookApp() (*App, error) {
	bin, err := exec.LookPath("herdr-app")
	if err != nil {
		return nil, err
	}

	return &App{bin: bin}, nil
}

// Space is a space of the open window as `herdr-app ls` shows it.
// IDs of spaces and tabs on another machine start with "<machine>/".
type Space struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Machine *string `json:"machine"`
	Tabs    []Tab   `json:"tabs"`
}

// Tab is a tab of a space. Terminals holds its terminal panes; mod panes are not listed.
type Tab struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Terminals []json.RawMessage `json:"terminals"`
}

// Spaces lists the spaces of the open window.
func (a *App) Spaces(ctx context.Context) ([]Space, error) {
	out, err := a.run(ctx, "ls")
	if err != nil {
		return nil, err
	}

	var v struct {
		Spaces []Space `json:"spaces"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return nil, fmt.Errorf("herdr-app ls: %w", err)
	}

	return v.Spaces, nil
}

// Do runs the app command with args as one JSON object and decodes its answer into result,
// which may be nil.
func (a *App) Do(ctx context.Context, command string, args, result any) error {
	data, err := json.Marshal(args)
	if err != nil {
		return err
	}

	out, err := a.run(ctx, "do", command, string(data))

	var failed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(out, &failed) == nil && failed.Error != "" {
		return fmt.Errorf("herdr-app %s: %s", command, failed.Error)
	}
	if err != nil {
		return err
	}
	if result == nil {
		return nil
	}

	return json.Unmarshal(out, result)
}

// run returns stdout even when herdr-app fails, since `do` reports its error there.
func (a *App) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, a.bin, args...)
	configure(cmd)

	out, err := cmd.Output()

	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		if exit.ExitCode() == noWindowExit {
			return out, ErrNoWindow
		}

		return out, fmt.Errorf("herdr-app %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
	}
	if err != nil {
		return out, fmt.Errorf("herdr-app %s: %w", args[0], err)
	}

	return out, nil
}
