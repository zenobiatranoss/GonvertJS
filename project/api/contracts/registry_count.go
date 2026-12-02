package contracts

// Count returns the number of contracts.
func (r *Registry) Count() int { return len(r.items) }
