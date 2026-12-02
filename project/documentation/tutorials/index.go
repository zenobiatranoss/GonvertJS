package tutorials

// Index stores tutorials.
type Index struct{ items []Tutorial }

func (i *Index) Add(t Tutorial) { i.items = append(i.items, t) }
func (i *Index) List() []Tutorial {
	out := make([]Tutorial, len(i.items))
	copy(out, i.items)
	return out
}
