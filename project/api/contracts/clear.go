package contracts

// Clear removes all contracts.
func (r *Registry) Clear() { r.items = nil }
