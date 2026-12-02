package flaketriage

// IsZero reports whether flake is zero.
func (f Flake) IsZero() bool { return f.TestName == "" && f.Reason == "" && f.Status == "" }
