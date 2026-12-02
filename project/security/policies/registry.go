package policies

// Registry stores security policies.
type Registry struct{ items []Policy }

func (r *Registry) Add(p Policy) { r.items = append(r.items, p) }
func (r *Registry) List() []Policy {
	out := make([]Policy, len(r.items))
	copy(out, r.items)
	return out
}
