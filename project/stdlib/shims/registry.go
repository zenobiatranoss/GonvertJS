package shims

// Registry stores shim definitions.
type Registry struct {
	shims map[string]Shim
}

// NewRegistry creates an empty shim registry.
func NewRegistry() *Registry {
	return &Registry{shims: map[string]Shim{}}
}

// Register adds a shim.
func (r *Registry) Register(shim Shim) {
	r.shims[shim.Package] = shim
}

// Lookup returns a shim by package.
func (r *Registry) Lookup(pkg string) (Shim, bool) {
	s, ok := r.shims[pkg]
	return s, ok
}
