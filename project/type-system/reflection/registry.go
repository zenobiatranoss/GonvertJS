package reflection

// Registry stores type metadata.
type Registry struct {
	types map[string]TypeInfo
}

// NewRegistry creates an empty reflection registry.
func NewRegistry() *Registry {
	return &Registry{types: map[string]TypeInfo{}}
}

// Register adds type metadata.
func (r *Registry) Register(info TypeInfo) {
	r.types[info.Name] = info
}

// Lookup returns type metadata by name.
func (r *Registry) Lookup(name string) (TypeInfo, bool) {
	info, ok := r.types[name]
	return info, ok
}
