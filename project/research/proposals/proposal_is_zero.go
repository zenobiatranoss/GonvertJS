package proposals

// IsZero reports whether proposal is zero.
func (p Proposal) IsZero() bool {
	return p.ID == "" && p.Title == "" && p.Status == "" && p.Summary == ""
}
