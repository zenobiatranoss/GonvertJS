package specs

// Count returns the number of specs.
func (r *Registry) Count() int { return len(r.items) }
