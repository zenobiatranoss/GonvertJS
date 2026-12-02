package governance

// Registry stores roles.
type Registry struct{ roles []Role }

// Add adds a role.
func (r *Registry) Add(role Role) { r.roles = append(r.roles, role) }

// List returns roles.
func (r *Registry) List() []Role { out := make([]Role, len(r.roles)); copy(out, r.roles); return out }
