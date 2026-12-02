package diagnostics

// Report groups diagnostics.
type Report struct {
	Items []Diagnostic
}

// HasErrors reports whether any error diagnostic exists.
func (r Report) HasErrors() bool {
	for _, d := range r.Items {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}
