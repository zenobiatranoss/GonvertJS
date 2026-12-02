package policies

// Count returns policy count.
func (r *Registry) Count() int { return len(r.items) }
