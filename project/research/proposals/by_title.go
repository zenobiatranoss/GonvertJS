package proposals

// ByTitle returns a proposal by title.
func (i *Index) ByTitle(title string) (Proposal, bool) {
	for _, p := range i.items {
		if p.Title == title {
			return p, true
		}
	}
	return Proposal{}, false
}
