package reflection

// HasPkgPath reports whether type has package path.
func (t TypeInfo) HasPkgPath() bool { return t.PkgPath != "" }
