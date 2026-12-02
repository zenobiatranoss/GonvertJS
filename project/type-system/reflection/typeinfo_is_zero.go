package reflection

// IsZero reports whether type info is zero.
func (t TypeInfo) IsZero() bool { return t.Name == "" && t.Kind == "" && t.PkgPath == "" }
