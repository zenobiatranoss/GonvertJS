package diagnostics

// IsError reports whether severity is error.
func (s Severity) IsError() bool { return s == SeverityError }
