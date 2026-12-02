package changelog

// Changelog stores changelog entries.
type Changelog struct{ items []Entry }

func (c *Changelog) Add(e Entry) { c.items = append(c.items, e) }
func (c *Changelog) List() []Entry {
	out := make([]Entry, len(c.items))
	copy(out, c.items)
	return out
}
