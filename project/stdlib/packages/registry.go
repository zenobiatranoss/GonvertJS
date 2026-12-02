package packages

// Registry stores stdlib package support statuses.
type Registry struct {
	items map[string]PackageStatus
}

// NewRegistry creates an empty stdlib registry.
func NewRegistry() *Registry {
	return &Registry{items: map[string]PackageStatus{}}
}

// Set adds or replaces a package status.
func (r *Registry) Set(status PackageStatus) {
	r.items[status.Name] = status
}

// Get returns a package status.
func (r *Registry) Get(name string) (PackageStatus, bool) {
	s, ok := r.items[name]
	return s, ok
}
