package shims

// IsZero reports whether shim is zero.
func (s Shim) IsZero() bool { return s.Package == "" && s.File == "" && len(s.Symbols) == 0 }
