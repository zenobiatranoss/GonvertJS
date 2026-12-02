package comparisons

// Index stores comparisons.
type Index struct{ items []Comparison }

func (i *Index) Add(c Comparison) { i.items = append(i.items, c) }
func (i *Index) List() []Comparison {
	out := make([]Comparison, len(i.items))
	copy(out, i.items)
	return out
}
