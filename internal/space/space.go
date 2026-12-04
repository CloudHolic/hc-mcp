// Package space keeps one herdr-app space per machine for the terminals hc-mcp starts,
// with the monitoring mod as its first tab.
package space

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/CloudHolic/hc-mcp/internal/hc"
	"github.com/CloudHolic/hc-mcp/internal/herdrapp"
)

const (
	fileName = "spaces.json"
	modName  = "hc-mcp"

	// shellWaitSeconds bounds the wait for the shell of a new space to end after its tab closes.
	shellWaitSeconds = 5
)

// Manager finds, makes and shows hc-mcp's spaces. Spaces are found by the IDs it recorded,
// never by name: a person's space can carry the same name after its folder.
type Manager struct {
	path      string
	localHome string
	app       *herdrapp.App
	hc        *hc.Client

	// mu keeps two calls of this process from making a space for the same machine.
	mu sync.Mutex
}

// NewManager keeps its records in dir. A non-empty localHome sets the starting folder
// for a new local space (such as the Linux home when herdr-app runs in WSL).
// A nil app means herdr-app is not on PATH.
func NewManager(dir, localHome string, app *herdrapp.App, client *hc.Client) *Manager {
	return &Manager{path: filepath.Join(dir, fileName), localHome: localHome, app: app, hc: client}
}

// ForRun returns the ID for the herdr.space label of a terminal started on machine
// ("" for this computer), making a space named name when its recorded one is gone.
// It returns "" when no space can be had: herdr-app is not on PATH or not open,
// and no space was recorded for machine.
func (m *Manager) ForRun(ctx context.Context, machine, name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	recs := readRecords(m.path)
	rec, ok := recs[machine]

	if m.app == nil {
		return recorded(rec, ok), nil
	}

	spaces, err := m.app.Spaces(ctx)
	if errors.Is(err, herdrapp.ErrNoWindow) {
		return recorded(rec, ok), nil
	}
	if err != nil {
		return "", err
	}

	if ok && find(spaces, rec.Space) != nil {
		return localID(rec.Space), nil
	}

	rec, err = m.create(ctx, machine, name)
	if err != nil {
		return "", err
	}

	recs[machine] = rec
	if err := writeRecords(m.path, recs); err != nil {
		return "", err
	}

	return localID(rec.Space), nil
}

// Show brings machine's space and its mod tab on screen, making the space
// or putting the mod tab back first when either is gone.
func (m *Manager) Show(ctx context.Context, machine, name string) error {
	if m.app == nil {
		return errors.New("herdr-app isn't on PATH")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	spaces, err := m.app.Spaces(ctx)
	if err != nil {
		return err
	}

	recs := readRecords(m.path)
	rec, ok := recs[machine]

	var sp *herdrapp.Space
	if ok {
		sp = find(spaces, rec.Space)
	}

	switch {
	case sp == nil:
		rec, err = m.create(ctx, machine, name)
	case !hasTab(sp, rec.Tab):
		rec.Tab, err = m.addTab(ctx, machine, rec.Space)
	}
	if err != nil {
		return err
	}

	if recs[machine] != rec {
		recs[machine] = rec
		if err := writeRecords(m.path, recs); err != nil {
			return err
		}
	}

	if err := m.app.Do(ctx, "space.select", map[string]string{"id": rec.Space}, nil); err != nil {
		return err
	}

	return m.app.Do(ctx, "tab.select", map[string]string{"id": rec.Tab}, nil)
}

// Visible reports for each machine whether a terminal started there now would show in herdr-app:
// with the window open a missing space is made, without it only a recorded one is used.
func (m *Manager) Visible(ctx context.Context) (func(machine string) bool, error) {
	recs := readRecords(m.path)
	onlyRecorded := func(machine string) bool {
		_, ok := recs[machine]
		return ok
	}

	if m.app == nil {
		return onlyRecorded, nil
	}

	_, err := m.app.Spaces(ctx)
	if errors.Is(err, herdrapp.ErrNoWindow) {
		return onlyRecorded, nil
	}
	if err != nil {
		return nil, err
	}

	return func(string) bool { return true }, nil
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

	return record{Space: made.Space, Tab: tab}, nil
}

// addTab puts the mod in a new first tab of space and returns the tab's ID.
func (m *Manager) addTab(ctx context.Context, machine, space string) (string, error) {
	var made struct {
		Tab string `json:"tab"`
	}
	args := map[string]any{
		"space": space,
		"mod":   modName,
		"props": map[string]string{"machine": machine},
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

// recorded is the label ID of rec when there is one, used when herdr-app can't be asked:
// the space lives in herdr-core, so it still exists if nobody closed it.
func recorded(rec record, ok bool) string {
	if !ok {
		return ""
	}

	return localID(rec.Space)
}

// localID drops the "<machine>/" prefix herdr-app puts on another machine's IDs,
// since labels use IDs local to their machine.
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
