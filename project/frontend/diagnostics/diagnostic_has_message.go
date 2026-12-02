package diagnostics

// HasMessage reports whether diagnostic has message.
func (d Diagnostic) HasMessage() bool { return d.Message != "" }
