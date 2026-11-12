package hc

import "context"

// Machine is one machine this core has added.
type Machine struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	Version   string `json:"version"`
	Temporary bool   `json:"temporary"`
}

// MachineList returns the machines this core has added.
// The local machine is never among them.
func (c *Client) MachineList(ctx context.Context) ([]Machine, error) {
	var out struct {
		Machines []Machine `json:"machines"`
	}

	if err := c.Call(ctx, "machine.list", nil, &out); err != nil {
		return nil, err
	}

	return out.Machines, nil
}
