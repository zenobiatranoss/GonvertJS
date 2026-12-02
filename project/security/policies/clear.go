package policies

// Clear removes all policies.
func (r *Registry) Clear() { r.items = nil }
