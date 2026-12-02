package reflection

// Count returns number of registered types.
func (r *Registry) Count() int { return len(r.types) }
