package releasenotes

// Index stores release notes.
type Index struct{ items []Note }

func (i *Index) Add(n Note)   { i.items = append(i.items, n) }
func (i *Index) List() []Note { out := make([]Note, len(i.items)); copy(out, i.items); return out }
