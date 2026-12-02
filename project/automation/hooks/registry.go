package hooks

// Registry stores hooks.
type Registry struct{ items []Hook }

func (r *Registry) Add(h Hook)   { r.items = append(r.items, h) }
func (r *Registry) List() []Hook { out := make([]Hook, len(r.items)); copy(out, r.items); return out }
