package specs

// List returns all specs.
func (r *Registry) List() []Spec {
	out := make([]Spec, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, s)
	}
	return out
}
