package environments

// IsZero reports whether environment is zero.
func (e Environment) IsZero() bool { return e.Name == "" && e.Platform == "" && e.Version == "" }
