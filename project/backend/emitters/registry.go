package emitters

// Registry stores emitters by kind.
type Registry struct {
	emitters map[string]NodeEmitter
}

// NewRegistry creates an empty emitter registry.
func NewRegistry() *Registry {
	return &Registry{emitters: map[string]NodeEmitter{}}
}

// Register adds an emitter.
func (r *Registry) Register(emitter NodeEmitter) {
	if emitter == nil {
		return
	}
	r.emitters[emitter.Kind()] = emitter
}

// Lookup returns an emitter by kind.
func (r *Registry) Lookup(kind string) (NodeEmitter, bool) {
	e, ok := r.emitters[kind]
	return e, ok
}
