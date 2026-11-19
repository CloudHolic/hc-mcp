package config

import "slices"

// Policy is what applies to one machine once its override has been laid over the global layer.
type Policy struct {
	Allowed            bool
	Permissions        Permissions
	DenyPaths          []string
	CwdRoots           []string
	CwdRootsEmpty      string
	ExecTimeoutSeconds int
	SpaceID            string
}

// Policy resolves the settings for machine.
// The empty name is the local machine. Returned lists are copies.
func (c *Config) Policy(machine string) Policy {
	o, allowed := c.LocalMachine, c.Machines.Local
	if machine != "" {
		o = c.PerMachine[machine]
		allowed = c.Machines.AllRemote || slices.Contains(c.Machines.Allow, machine)
	}
	d := c.Defaults

	return Policy{
		Allowed:            allowed,
		Permissions:        d.Permissions.with(o.Permissions),
		DenyPaths:          slices.Clone(pick(o.DenyPaths, d.DenyPaths)),
		CwdRoots:           slices.Clone(pick(o.CwdRoots, d.CwdRoots)),
		CwdRootsEmpty:      pick(o.CwdRootsEmpty, d.CwdRootsEmpty),
		ExecTimeoutSeconds: pick(o.ExecTimeoutSeconds, d.ExecTimeoutSeconds),
		SpaceID:            o.SpaceID,
	}
}

// Allows reports whether allow holds on at least one machine the server may reach.
func (c *Config) Allows(allow func(Permissions) bool) bool {
	if c.Machines.Local && allow(c.Policy("").Permissions) {
		return true
	}

	if c.Machines.AllRemote {
		if allow(c.Defaults.Permissions) {
			return true
		}

		for m := range c.PerMachine {
			if allow(c.Policy(m).Permissions) {
				return true
			}
		}

		return false
	}

	for _, m := range c.Machines.Allow {
		if allow(c.Policy(m).Permissions) {
			return true
		}
	}

	return false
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
