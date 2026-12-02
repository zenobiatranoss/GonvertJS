package reflection

// HasPkgPathField reports whether type info has package path.
func (t TypeInfo) HasPkgPathField() bool { return t.PkgPath != "" }
