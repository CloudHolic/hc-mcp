// Package space keeps one herdr-app space per machine for the terminals hc-mcp starts,
// with the monitoring mod as its first tab.
package space

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/CloudHolic/hc-mcp/internal/hc"
	"github.com/CloudHolic/hc-mcp/internal/herdrapp"
)

const (
	// modName is the mod's folder in herdr-app and the name of the tab that shows it.
	modName = "hc-mcp"

	// shellWaitSeconds bounds the wait for the shell of a new space to end after its tab closes.
	shellWaitSeconds = 5

	// readTimeout bounds how long Visible waits for a machine that does not answer.
	readTimeout = 5 * time.Second
)

// Manager finds, makes and shows hc-mcp's spaces. Each machine keeps the record of its own space,
// so every computer that reaches it uses the same one.
type Manager struct {
	localHome string
	app       *herdrapp.App
	hc        *hc.Client

	// mu keeps two calls of this process from making a space for the same machine.
	mu sync.Mutex
}

// NewManager returns a Manager. A non-empty localHome sets the starting folder
// for a new local space (such as the Linux home when herdr-app runs in WSL).
// A nil app means herdr-app is not on PATH.
func NewManager(localHome string, app *herdrapp.App, client *hc.Client) *Manager {
	return &Manager{localHome: localHome, app: app, hc: client}
}

// ForRun returns the ID for the herdr.space label of a terminal started on machine
// ("" for this computer), making a space named name when there is none.
// It returns "" when no space can be had: herdr-app is not on PATH or not open,
// and no space was recorded on machine.
func (m *Manager) ForRun(ctx context.Context, machine, name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	spaces, err := m.spaces(ctx)
	if errors.Is(err, herdrapp.ErrNoWindow) {
		// The space lives in herdr-core, so a recorded one still exists if nobody closed it.
		rec, _, err := m.read(ctx, machine)
		return rec.Space, err
	}
	if err != nil {
		return "", err
	}

	rec, _, err := m.ensure(ctx, spaces, machine, name)

	return rec.Space, err
}

// Show brings machine's space and its mod tab on screen, making the space
// or putting the mod tab back first when either is gone.
func (m *Manager) Show(ctx context.Context, machine, name string) error {
	if m.app == nil {
		return errors.New("herdr-app isn't on PATH")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	spaces, err := m.spaces(ctx)
	if err != nil {
		return err
	}

	rec, version, err := m.ensure(ctx, spaces, machine, name)
	if err != nil {
		return err
	}

	// A space made just now is not in spaces, and has its tab.
	if sp := find(spaces, appID(machine, rec.Space)); sp != nil && !hasTab(sp, appID(machine, rec.Tab)) {
		tab, err := m.addTab(ctx, machine, sp.ID)
		if err != nil {
			return err
		}

		rec.Tab = localID(tab)
		if rec, _, err = m.save(ctx, machine, rec, version); err != nil {
			return err
		}
	}

	if err := m.app.Do(ctx, "space.select", map[string]string{"id": appID(machine, rec.Space)}, nil); err != nil {
		return err
	}

	return m.app.Do(ctx, "tab.select", map[string]string{"id": appID(machine, rec.Tab)}, nil)
}

// Visible reports for each of machines whether a terminal started there now would show in herdr-app:
// with the window open a missing space is made, without it only a recorded one is used.
func (m *Manager) Visible(ctx context.Context, machines []string) (map[string]bool, error) {
	visible := make(map[string]bool, len(machines))

	_, err := m.spaces(ctx)
	if err == nil {
		for _, name := range machines {
			visible[name] = true
		}

		return visible, nil
	}
	if !errors.Is(err, herdrapp.ErrNoWindow) {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, name := range machines {
		wg.Go(func() {
			rec, _, err := m.read(ctx, name)
			if err != nil {
				fmt.Fprintf(os.Stderr, "hc-mcp: space of machine %q: %v\n", name, err)
				return
			}

			mu.Lock()
			defer mu.Unlock()

			visible[name] = rec.Space != ""
		})
	}
	wg.Wait()

	return visible, nil
}

// create makes a space whose only tab is the mod. space.new always opens a shell in a first tab,
// so the mod tab goes in front and the shell is closed.
func (m *Manager) create(ctx context.Context, machine, name string) (record, error) {
	args := map[string]any{"name": name, "machine": machine, "focus": false}
	if machine == "" {
		// Scripts start a local space in the focused terminal's folder, which is arbitrary here.
		home := m.localHome
		if home == "" {
			var err error
			if home, err = os.UserHomeDir(); err != nil {
				return record{}, err
			}
		}
		args["folder"] = home
	}

	var made struct {
		Space    string `json:"space"`
		Tab      string `json:"tab"`
		Terminal string `json:"terminal"`
	}
	if err := m.app.Do(ctx, "space.new", args, &made); err != nil {
		return record{}, err
	}

	tab, err := m.addTab(ctx, machine, made.Space)
	if err != nil {
		return record{}, err
	}

	m.dropShell(ctx, made.Tab, made.Terminal)

	return record{Space: localID(made.Space), Tab: localID(tab)}, nil
}

// spaces lists the spaces of the open window. Without herdr-app on PATH there is no window to ask either.
func (m *Manager) spaces(ctx context.Context) ([]herdrapp.Space, error) {
	if m.app == nil {
		return nil, herdrapp.ErrNoWindow
	}

	return m.app.Spaces(ctx)
}

// ensure returns the record of machine's space and its version. When the recorded space is not among spaces,
// it records the one that already shows the mod, or else makes one named name.
func (m *Manager) ensure(ctx context.Context, spaces []herdrapp.Space, machine, name string) (record, uint64, error) {
	rec, version, err := m.read(ctx, machine)
	if err != nil {
		return record{}, 0, err
	}
	if rec.Space != "" && find(spaces, appID(machine, rec.Space)) != nil {
		return rec, version, nil
	}

	if rec, ok := unrecorded(spaces, machine); ok {
		return m.save(ctx, machine, rec, version)
	}

	made, err := m.create(ctx, machine, name)
	if err != nil {
		return record{}, 0, err
	}

	rec, version, err = m.save(ctx, machine, made, version)
	if err == nil && rec != made {
		// Another computer made one at the same moment, and only the recorded one is used.
		err = m.app.Do(ctx, "space.close", map[string]any{"id": appID(machine, made.Space), "confirmed": true}, nil)
	}

	return rec, version, err
}

// addTab puts the mod in a new first tab of space and returns the tab's ID.
func (m *Manager) addTab(ctx context.Context, machine, space string) (string, error) {
	var made struct {
		Tab string `json:"tab"`
	}
	args := map[string]any{
		"space": space,
		"mod":   modName,
		"props": map[string]string{"machine": machine, "space": localID(space)},
		"name":  modName,
		"focus": false,
	}
	if err := m.app.Do(ctx, "tab.new", args, &made); err != nil {
		return "", err
	}

	if err := m.app.Do(ctx, "tab.move", map[string]any{"id": made.Tab, "index": 0}, nil); err != nil {
		return "", err
	}

	return made.Tab, nil
}

// dropShell closes the shell tab of a new space and removes its terminal, which herdr-core keeps
// as finished. The space works without this, so a failure is only reported.
func (m *Manager) dropShell(ctx context.Context, tab, terminal string) {
	err := m.app.Do(ctx, "tab.close", map[string]any{"id": tab, "confirmed": true}, nil)
	if err == nil {
		_, err = m.hc.Wait(ctx, terminal, shellWaitSeconds, "")
	}
	if err == nil {
		err = m.hc.Remove(ctx, terminal)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "hc-mcp: closing the shell %s of a new space: %v\n", terminal, err)
	}
}

// unrecorded finds a space on machine that shows the mod although the machine has no valid record of it:
// hc-mcp up to 0.2.0 kept its records on each computer. Only the mod's tab has its name and no terminals.
func unrecorded(spaces []herdrapp.Space, machine string) (record, bool) {
	for _, sp := range spaces {
		if sp.ID != appID(machine, localID(sp.ID)) {
			continue
		}

		for _, t := range sp.Tabs {
			if t.Name == modName && len(t.Terminals) == 0 {
				return record{Space: localID(sp.ID), Tab: localID(t.ID)}, true
			}
		}
	}

	return record{}, false
}

// appID is the ID herdr-app uses for a space or tab on machine: other machines' IDs start with "<machine>/".
func appID(machine, id string) string {
	if machine == "" {
		return id
	}

	return machine + "/" + id
}

// localID drops that prefix. Records and labels use IDs local to their machine.
func localID(id string) string {
	return id[strings.LastIndexByte(id, '/')+1:]
}

func find(spaces []herdrapp.Space, id string) *herdrapp.Space {
	for i := range spaces {
		if spaces[i].ID == id {
			return &spaces[i]
		}
	}

	return nil
}

func hasTab(sp *herdrapp.Space, id string) bool {
	for _, t := range sp.Tabs {
		if t.ID == id {
			return true
		}
	}

	return false
}
