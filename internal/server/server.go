// Package server builds the MCP server and registers its tools.
package server

import (
	"encoding/base64"
	"path/filepath"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	hcmcp "github.com/CloudHolic/hc-mcp"
	"github.com/CloudHolic/hc-mcp/internal/activity"
	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
	"github.com/CloudHolic/hc-mcp/internal/space"
	"github.com/CloudHolic/hc-mcp/internal/update"
)

type tools struct {
	store   *config.Store
	guard   config.Guard
	hc      *hc.Client
	log     *activity.Log
	spaces  *space.Manager
	updates *update.Updater

	srv    *mcp.Server
	prefix string
	defs   []toolDef

	mu sync.Mutex
	// shown maps each listed tool, without the prefix, to the description it was registered with.
	shown map[string]string
}

// New builds the server. Tool names take the tools.prefix in effect at startup;
// which tools are listed follows the configuration while the server runs.
func New(store *config.Store, client *hc.Client, guard config.Guard, spaces *space.Manager, updates *update.Updater) (*mcp.Server, error) {
	cfg, err := store.Current()
	if err != nil {
		return nil, err
	}

	s := mcp.NewServer(&mcp.Implementation{
		Name:       "hc-mcp",
		Version:    updates.Version(),
		WebsiteURL: "https://github.com/CloudHolic/hc-mcp",
		Icons: []mcp.Icon{{
			Source:   "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(hcmcp.IconSVG),
			MIMEType: "image/svg+xml",
			Sizes:    []string{"any"},
		}},
	}, &mcp.ServerOptions{Instructions: instructions})
	t := &tools{
		store: store,
		guard: guard,
		hc:    client,
		// Inside the guarded folder, so file tools can neither read nor rewrite the record.
		log:     activity.New(client, filepath.Join(guard.Dir, activity.DirName)),
		spaces:  spaces,
		updates: updates,
		srv:     s,
		prefix:  cfg.Tools.Prefix,
		shown:   map[string]string{},
	}
	t.defs = t.catalog()
	t.sync(cfg)
	s.AddReceivingMiddleware(t.logCalls, t.refresh)

	return s, nil
}
