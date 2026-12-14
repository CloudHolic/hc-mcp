// Package settings keeps the settings of a machine in a document of that machine's own core,
// so that every computer that reaches the machine follows the same ones.
package settings

import (
	"context"
	"encoding/json"

	"github.com/CloudHolic/hc-mcp/internal/config"
	"github.com/CloudHolic/hc-mcp/internal/hc"
)

// Doc is the name of that document. It cannot be configured, because every computer has to find the same one.
const Doc = "hc-mcp-settings"

// Write replaces the settings of machine, or of this computer when machine is empty, if they are still
// at version, and returns their new version. Invalid data is never written; null removes every setting.
func Write(ctx context.Context, client *hc.Client, machine string, data json.RawMessage, version uint64) (uint64, error) {
	if _, err := config.ParseOverride(data); err != nil {
		return 0, err
	}

	return client.DocSet(ctx, machine, Doc, data, version)
}
