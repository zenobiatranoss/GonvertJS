package policies

// ByName returns a policy by name.
func (r *Registry) ByName(name string) (Policy, bool) {
	for _, p := range r.items {
		if p.Name == name {
			return p, true
		}
	}
	return Policy{}, false
}
