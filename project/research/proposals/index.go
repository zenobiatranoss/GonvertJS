package proposals

// Index stores proposals.
type Index struct{ items []Proposal }

func (i *Index) Add(p Proposal) { i.items = append(i.items, p) }
func (i *Index) List() []Proposal {
	out := make([]Proposal, len(i.items))
	copy(out, i.items)
	return out
}
