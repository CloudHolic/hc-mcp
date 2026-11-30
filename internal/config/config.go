// Package config loads, validates and resolves the hc-mcp configuration file.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Config is the whole hc-mcp configuration file.
type Config struct {
	Owner             string                     `json:"owner"`
	NamePrefix        string                     `json:"name_prefix"`
	SpaceName         string                     `json:"space_name"`
	AllowWithoutSpace bool                       `json:"allow_without_space"`
	TimeZone          string                     `json:"time_zone"`
	Tools             Tools                      `json:"tools"`
	Config            ConfigOptions              `json:"config"`
	Run               Run                        `json:"run"`
	Wait              Wait                       `json:"wait"`
	Read              Read                       `json:"read"`
	FileRead          FileRead                   `json:"file_read"`
	Log               Log                        `json:"log"`
	Update            Update                     `json:"update"`
	Machines          Machines                   `json:"machines"`
	Defaults          MachineSettings            `json:"defaults"`
	PerMachine        map[string]MachineOverride `json:"per_machine"`
	LocalMachine      MachineOverride            `json:"local_machine"`
	Monitor           json.RawMessage            `json:"monitor"`

	loc *time.Location
}

// Location returns the time zone named by time_zone.
func (c *Config) Location() *time.Location {
	return c.loc
}

// Tools controls which tools are listed and how they are named.
type Tools struct {
	Expose string `json:"expose"`
	Prefix string `json:"prefix"`
}

// ConfigOptions controls how the server treats this file itself.
type ConfigOptions struct {
	OnInvalid string `json:"on_invalid"`
}

// Run holds the settings of the run tool.
type Run struct {
	WaitSeconds    int    `json:"wait_seconds"`
	TailLines      int    `json:"tail_lines"`
	Prefer         string `json:"prefer"`
	KeepFinished   int    `json:"keep_finished"`
	OnNameConflict string `json:"on_name_conflict"`
}

// Wait holds the settings of the wait tool.
type Wait struct {
	DefaultSeconds int `json:"default_seconds"`
}

// Read holds the settings of the read tool.
type Read struct {
	DefaultLines int `json:"default_lines"`
}

// FileRead holds the settings of the file_read tool.
type FileRead struct {
	DefaultLines int `json:"default_lines"`
}

// Log holds the settings of the activity log.
type Log struct {
	Enabled      bool     `json:"enabled"`
	Doc          string   `json:"doc"`
	Size         int      `json:"size"`
	SummaryChars int      `json:"summary_chars"`
	OnFailure    string   `json:"on_failure"`
	Files        LogFiles `json:"files"`
}

// LogFiles holds the settings of the activity log's local file archive.
type LogFiles struct {
	Enabled       bool `json:"enabled"`
	MaxBytes      int  `json:"max_bytes"`
	RetentionDays int  `json:"retention_days"`
}

// Update controls how hc-mcp learns of and applies its own new releases.
type Update struct {
	Check bool `json:"check"`
	Tool  bool `json:"tool"`
}

// Machines selects which machines the model may reach.
type Machines struct {
	AllRemote bool     `json:"all_remote"`
	Allow     []string `json:"allow"`
	Local     bool     `json:"local"`
}

// Permissions is the full set of switches for one machine.
type Permissions struct {
	Own       OwnPerms   `json:"own"`
	Others    OtherPerms `json:"others"`
	Exec      bool       `json:"exec"`
	FileRead  bool       `json:"file_read"`
	FileWrite bool       `json:"file_write"`
	FileEdit  bool       `json:"file_edit"`
}

// PermissionsOverride is Permissions with every switch optional.
type PermissionsOverride struct {
	Own       *OwnPermsOverride   `json:"own"`
	Others    *OtherPermsOverride `json:"others"`
	Exec      *bool               `json:"exec"`
	FileRead  *bool               `json:"file_read"`
	FileWrite *bool               `json:"file_write"`
	FileEdit  *bool               `json:"file_edit"`
}

// OwnPerms applies to terminals carrying this server's owner label.
type OwnPerms struct {
	Run   bool `json:"run"`
	Read  bool `json:"read"`
	Wait  bool `json:"wait"`
	List  bool `json:"list"`
	Input bool `json:"input"`
	Kill  bool `json:"kill"`
}

// OwnPermsOverride is OwnPerms with every switch optional.
type OwnPermsOverride struct {
	Run   *bool `json:"run"`
	Read  *bool `json:"read"`
	Wait  *bool `json:"wait"`
	List  *bool `json:"list"`
	Input *bool `json:"input"`
	Kill  *bool `json:"kill"`
}

// OtherPerms applies to every other terminal.
type OtherPerms struct {
	Read  bool `json:"read"`
	Wait  bool `json:"wait"`
	List  bool `json:"list"`
	Input bool `json:"input"`
	Kill  bool `json:"kill"`
}

// OtherPermsOverride is OtherPerms with every switch optional.
type OtherPermsOverride struct {
	Read  *bool `json:"read"`
	Wait  *bool `json:"wait"`
	List  *bool `json:"list"`
	Input *bool `json:"input"`
	Kill  *bool `json:"kill"`
}

// MachineSettings is the global layer every machine starts from.
type MachineSettings struct {
	Permissions        Permissions `json:"permissions"`
	DenyPaths          []string    `json:"deny_paths"`
	CwdRoots           []string    `json:"cwd_roots"`
	CwdRootsEmpty      string      `json:"cwd_roots_empty"`
	ExecTimeoutSeconds int         `json:"exec_timeout_seconds"`
}

// MachineOverride replaces the global layer field by field. A nil field falls back to it,
// while an empty list is kept as written: clearing a list is a deliberate choice,
// not a request for the global value.
type MachineOverride struct {
	Permissions        *PermissionsOverride `json:"permissions"`
	DenyPaths          *[]string            `json:"deny_paths"`
	CwdRoots           *[]string            `json:"cwd_roots"`
	CwdRootsEmpty      *string              `json:"cwd_roots_empty"`
	ExecTimeoutSeconds *int                 `json:"exec_timeout_seconds"`
}

// Default returns the configuration used when no file exists.
// Every list is freshly allocated because Parse decodes over the result.
func Default() *Config {
	return &Config{
		Owner:      "hc-mcp",
		NamePrefix: "mcp-",
		SpaceName:  "hc-mcp",
		TimeZone:   "Local",
		Tools:      Tools{Expose: "allowed"},
		Config:     ConfigOptions{OnInvalid: "deny_all"},
		Run: Run{
			WaitSeconds:    170,
			TailLines:      50,
			Prefer:         "new",
			KeepFinished:   20,
			OnNameConflict: "suffix",
		},
		Wait:     Wait{DefaultSeconds: 170},
		Read:     Read{DefaultLines: 200},
		FileRead: FileRead{DefaultLines: 2000},
		Log: Log{
			Enabled:      true,
			Doc:          "hc-mcp-log",
			Size:         500,
			SummaryChars: 200,
			OnFailure:    "warn",
			Files: LogFiles{
				Enabled:       true,
				MaxBytes:      10 << 20,
				RetentionDays: 30,
			},
		},
		Update:   Update{Check: true},
		Machines: Machines{Allow: []string{}},
		Defaults: MachineSettings{
			Permissions: Permissions{
				Own:      OwnPerms{Run: true, Read: true, Wait: true, List: true, Input: true, Kill: true},
				FileRead: true,
			},
			DenyPaths:          []string{".env*", "**/.ssh/**", "*.pem", "*.key"},
			CwdRoots:           []string{},
			CwdRootsEmpty:      "allow",
			ExecTimeoutSeconds: 60,
		},
		loc: time.Local,
	}
}

// DefaultPath returns ~/.config/hc-mcp/config.json.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".config", "hc-mcp", "config.json"), nil
}
