package typechecker

// IsZero reports whether diagnostic is zero.
func (d Diagnostic) IsZero() bool { return d.Code == "" && d.Message == "" && d.Line == 0 }
