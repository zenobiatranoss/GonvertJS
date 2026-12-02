package flaketriage

// HasTestName reports whether flake has test name.
func (f Flake) HasTestName() bool { return f.TestName != "" }
