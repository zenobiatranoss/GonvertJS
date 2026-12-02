package typechecker

// HasCode reports whether diagnostic has code.
func (d Diagnostic) HasCode() bool { return d.Code != "" }
