package flaketriage

// HasReason reports whether flake has reason.
func (f Flake) HasReason() bool { return f.Reason != "" }
