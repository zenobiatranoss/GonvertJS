package guides

// Index stores guides.
type Index struct{ items []Guide }

func (i *Index) Add(g Guide)   { i.items = append(i.items, g) }
func (i *Index) List() []Guide { out := make([]Guide, len(i.items)); copy(out, i.items); return out }
