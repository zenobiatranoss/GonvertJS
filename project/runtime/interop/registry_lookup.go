package interop

// LookupByPackage returns bindings for a package.
func (r *Registry) LookupByPackage(pkg string) []Binding {
	var out []Binding
	for _, b := range r.bindings {
		if b.Package == pkg {
			out = append(out, b)
		}
	}
	return out
}
