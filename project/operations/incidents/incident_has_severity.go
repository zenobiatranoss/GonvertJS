package incidents

// HasSeverity reports whether incident has severity.
func (i Incident) HasSeverity() bool { return i.Severity != "" }
