package config

import "slices"

// Policy is what applies to one machine once its override has been laid over the global layer.
type Policy struct {
	Permissions        Permissions
	DenyPaths          []string
	CwdRoots           []string
	CwdRootsEmpty      string
	ExecTimeoutSeconds int
}

// Reaches reports whether the server may reach machine. The empty name is the local machine.
func (c *Config) Reaches(machine string) bool {
	if machine == "" {
		return c.Machines.Local
	}

	return c.Machines.AllRemote || slices.Contains(c.Machines.Allow, machine)
}

// Override returns what the file itself holds for machine, and whether that is anything at all.
// A machine keeps its own settings, but values still in the file win over them.
func (c *Config) Override(machine string) (MachineOverride, bool) {
	o := c.LocalMachine
	if machine != "" {
		o = c.PerMachine[machine]
	}

	if o.Permissions.empty() {
		o.Permissions = nil
	}

	return o, o != MachineOverride{}
}

// Policy lays o over the global layer. Returned lists are copies.
func (c *Config) Policy(o MachineOverride) Policy {
	d := c.Defaults

	return Policy{
		Permissions:        d.Permissions.with(o.Permissions),
		DenyPaths:          slices.Clone(pick(o.DenyPaths, d.DenyPaths)),
		CwdRoots:           slices.Clone(pick(o.CwdRoots, d.CwdRoots)),
		CwdRootsEmpty:      pick(o.CwdRootsEmpty, d.CwdRootsEmpty),
		ExecTimeoutSeconds: pick(o.ExecTimeoutSeconds, d.ExecTimeoutSeconds),
	}
}

// empty reports whether o sets no switch, as after the last one in a group was taken out.
func (o *PermissionsOverride) empty() bool {
	if o == nil {
		return true
	}

	rest := *o
	if rest.Own != nil && *rest.Own == (OwnPermsOverride{}) {
		rest.Own = nil
	}
	if rest.Others != nil && *rest.Others == (OtherPermsOverride{}) {
		rest.Others = nil
	}

	return rest == PermissionsOverride{}
}

func pick[T any](override *T, base T) T {
	if override != nil {
		return *override
	}
	return base
}

func (p Permissions) with(o *PermissionsOverride) Permissions {
	if o == nil {
		return p
	}

	if own := o.Own; own != nil {
		p.Own.Run = pick(own.Run, p.Own.Run)
		p.Own.Read = pick(own.Read, p.Own.Read)
		p.Own.Wait = pick(own.Wait, p.Own.Wait)
		p.Own.List = pick(own.List, p.Own.List)
		p.Own.Input = pick(own.Input, p.Own.Input)
		p.Own.Kill = pick(own.Kill, p.Own.Kill)
	}

	if others := o.Others; others != nil {
		p.Others.Read = pick(others.Read, p.Others.Read)
		p.Others.Wait = pick(others.Wait, p.Others.Wait)
		p.Others.List = pick(others.List, p.Others.List)
		p.Others.Input = pick(others.Input, p.Others.Input)
		p.Others.Kill = pick(others.Kill, p.Others.Kill)
	}

	p.Exec = pick(o.Exec, p.Exec)
	p.FileRead = pick(o.FileRead, p.FileRead)
	p.FileWrite = pick(o.FileWrite, p.FileWrite)
	p.FileEdit = pick(o.FileEdit, p.FileEdit)

	return p
}
