package flaketriage

// HasStatus reports whether flake has status.
func (f Flake) HasStatus() bool { return f.Status != "" }
