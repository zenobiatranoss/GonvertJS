package interop

// Registry stores host bindings.
type Registry struct {
	bindings []Binding
}

// Add registers a binding.
func (r *Registry) Add(binding Binding) {
	r.bindings = append(r.bindings, binding)
}

// List returns all bindings.
func (r *Registry) List() []Binding {
	out := make([]Binding, len(r.bindings))
	copy(out, r.bindings)
	return out
}
