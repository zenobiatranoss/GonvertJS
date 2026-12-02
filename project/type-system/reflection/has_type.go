package reflection

// Has reports whether a type name exists.
func (r *Registry) Has(name string) bool {
	_, ok := r.Lookup(name)
	return ok
}
