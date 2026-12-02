package policies

// Enforced returns enforced policies.
func (r *Registry) Enforced() []Policy {
	var out []Policy
	for _, p := range r.items {
		if p.Enforced {
			out = append(out, p)
		}
	}
	return out
}
