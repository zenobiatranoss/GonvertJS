package threatmodels

// HasMitigation reports whether threat has mitigation.
func (t Threat) HasMitigation() bool { return t.Mitigation != "" }
