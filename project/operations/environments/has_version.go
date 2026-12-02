package environments

// HasVersion reports whether environment has version.
func (e Environment) HasVersion() bool { return e.Version != "" }
