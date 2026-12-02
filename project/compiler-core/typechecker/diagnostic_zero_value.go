package typechecker

// Zero reports whether diagnostic has no meaningful content.
func (d Diagnostic) Zero() bool { return d.Code == "" && d.Message == "" && d.Line == 0 }
