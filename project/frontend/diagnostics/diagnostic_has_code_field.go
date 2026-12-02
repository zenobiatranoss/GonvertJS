package diagnostics

// HasCodeField reports whether diagnostic has code.
func (d Diagnostic) HasCodeField() bool { return d.Code != "" }
