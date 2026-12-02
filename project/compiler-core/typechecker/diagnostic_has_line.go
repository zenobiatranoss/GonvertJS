package typechecker

// HasLine reports whether diagnostic has a line.
func (d Diagnostic) HasLine() bool { return d.Line > 0 }
