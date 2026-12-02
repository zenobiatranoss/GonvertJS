package contracts

// HasName reports whether a contract name exists.
func (r *Registry) HasName(name string) bool {
	for _, item := range r.items {
		if item.Name == name {
			return true
		}
	}
	return false
}
