package environments

// Registry stores environments.
type Registry struct{ items []Environment }

func (r *Registry) Add(e Environment) { r.items = append(r.items, e) }
func (r *Registry) List() []Environment {
	out := make([]Environment, len(r.items))
	copy(out, r.items)
	return out
}
