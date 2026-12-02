package specs

// Registry stores specs.
type Registry struct {
	items map[string]Spec
}

// NewRegistry creates an empty spec registry.
func NewRegistry() *Registry { return &Registry{items: map[string]Spec{}} }

// Add stores a spec.
func (r *Registry) Add(s Spec) { r.items[s.ID] = s }

// Get returns a spec by ID.
func (r *Registry) Get(id string) (Spec, bool) { s, ok := r.items[id]; return s, ok }
