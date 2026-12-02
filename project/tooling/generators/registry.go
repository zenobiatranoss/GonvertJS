package generators

// Registry stores generators.
type Registry struct {
	items []Generator
}

// Add registers a generator.
func (r *Registry) Add(g Generator) {
	if g != nil {
		r.items = append(r.items, g)
	}
}

// List returns registered generators.
func (r *Registry) List() []Generator {
	out := make([]Generator, len(r.items))
	copy(out, r.items)
	return out
}
