package diagnostics

// HasFile reports whether diagnostic has file.
func (d Diagnostic) HasFile() bool { return d.File != "" }
