package audits

// HasSummary reports whether audit has summary.
func (a Audit) HasSummary() bool { return a.Summary != "" }
