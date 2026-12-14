package space

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/CloudHolic/hc-mcp/internal/hc"
)

// docName names the document in which a machine's own core keeps the record of its space.
// It cannot be configured, because every computer has to find the same one.
const docName = "hc-mcp-space"

// record is the space hc-mcp made on a machine and its mod tab. The IDs carry no "<machine>/" prefix,
// since each computer may have another name for the machine.
type record struct {
	Space string `json:"space"`
	Tab   string `json:"tab"`
}

// read returns the record on machine and its version; the record is empty when there is none.
func (m *Manager) read(ctx context.Context, machine string) (record, uint64, error) {
	value, version, err := m.hc.DocGet(ctx, machine, docName)
	if err != nil {
		return record{}, 0, err
	}

	var rec record
	if err := json.Unmarshal(value, &rec); err != nil {
		fmt.Fprintf(os.Stderr, "hc-mcp: doc %s of machine %q: %v; recording the space again\n", docName, machine, err)
		return record{}, version, nil
	}

	return rec, version, nil
}

// save replaces the record on machine if it is still at version, and returns the record that counts with
// its version: when another hc-mcp recorded a space first, that is the other one's.
func (m *Manager) save(ctx context.Context, machine string, rec record, version uint64) (record, uint64, error) {
	version, err := m.hc.DocSet(ctx, machine, docName, rec, version)
	if e, ok := errors.AsType[*hc.Error](err); ok && e.Kind == "conflict" {
		return m.read(ctx, machine)
	}

	return rec, version, err
}
