package diagrams

// Catalog stores diagram metadata.
type Catalog struct {
	items []Diagram
}

// Add registers a diagram.
func (c *Catalog) Add(d Diagram) { c.items = append(c.items, d) }

// List returns diagrams.
func (c *Catalog) List() []Diagram {
	out := make([]Diagram, len(c.items))
	copy(out, c.items)
	return out
}
