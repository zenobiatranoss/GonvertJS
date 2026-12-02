package shims

// HasFile reports whether shim has file.
func (s Shim) HasFile() bool { return s.File != "" }
