package emitters

// Has reports whether a kind is registered.
func (r *Registry) Has(kind string) bool { _, ok := r.Lookup(kind); return ok }
