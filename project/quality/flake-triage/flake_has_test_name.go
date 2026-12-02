package flaketriage

// HasTestNameField reports whether flake has test name.
func (f Flake) HasTestNameField() bool { return f.TestName != "" }
