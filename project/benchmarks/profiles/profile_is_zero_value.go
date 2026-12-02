package profiles

// IsZeroValue reports whether profile is zero.
func (p Profile) IsZeroValue() bool { return p.Name == "" && p.Format == "" && p.Path == "" }
