package policies

// HasName reports whether a policy name exists.
func (r *Registry) HasName(name string) bool {
	_, ok := r.ByName(name)
	return ok
}
