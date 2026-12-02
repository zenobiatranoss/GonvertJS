package diagnostics

// HasFileLine reports whether diagnostic has file and line.
func (d Diagnostic) HasFileLine() bool { return d.File != "" && d.Line > 0 }
