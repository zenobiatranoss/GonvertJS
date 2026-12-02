package diagnostics

// IsZero reports whether diagnostic is zero.
func (d Diagnostic) IsZero() bool {
	return d.Severity == "" && d.Code == "" && d.Message == "" && d.File == "" && d.Line == 0 && d.Column == 0
}
