package interop

// Hosts returns distinct hosts in the registry.
func (r *Registry) Hosts() []Host {
	seen := map[Host]bool{}
	var out []Host
	for _, b := range r.bindings {
		if !seen[b.Host] {
			seen[b.Host] = true
			out = append(out, b.Host)
		}
	}
	return out
}
