package proposals

// HasSummary reports whether proposal has summary.
func (p Proposal) HasSummary() bool { return p.Summary != "" }
