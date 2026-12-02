package governance

// IsZero reports whether role is zero.
func (r Role) IsZero() bool { return r.Name == "" && len(r.Permissions) == 0 }
