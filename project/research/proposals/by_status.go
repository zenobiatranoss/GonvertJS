package proposals

// ByStatus returns proposals with the given status.
func (i *Index) ByStatus(status string) []Proposal {
	var out []Proposal
	for _, p := range i.items {
		if p.Status == status {
			out = append(out, p)
		}
	}
	return out
}
