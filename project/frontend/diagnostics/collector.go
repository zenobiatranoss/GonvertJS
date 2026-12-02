package diagnostics

// Collector collects diagnostics.
type Collector struct {
	items []Diagnostic
}

// Add appends a diagnostic.
func (c *Collector) Add(d Diagnostic) {
	c.items = append(c.items, d)
}

// List returns collected diagnostics.
func (c *Collector) List() []Diagnostic {
	out := make([]Diagnostic, len(c.items))
	copy(out, c.items)
	return out
}
