package diagnostics

// IsWarning reports whether severity is warning.
func (s Severity) IsWarning() bool { return s == SeverityWarning }
