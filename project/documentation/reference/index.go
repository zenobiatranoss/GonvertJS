package reference

// Index stores reference entries.
type Index struct{ items []Entry }

func (i *Index) Add(e Entry)   { i.items = append(i.items, e) }
func (i *Index) List() []Entry { out := make([]Entry, len(i.items)); copy(out, i.items); return out }
