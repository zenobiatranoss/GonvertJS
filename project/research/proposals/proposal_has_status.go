package proposals

// HasStatus reports whether proposal has status.
func (p Proposal) HasStatus() bool { return p.Status != "" }
