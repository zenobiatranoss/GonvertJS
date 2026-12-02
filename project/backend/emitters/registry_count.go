package emitters

// Count returns the number of registered emitters.
func (r *Registry) Count() int { return len(r.emitters) }
