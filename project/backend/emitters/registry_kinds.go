package emitters

// Kinds returns registered emitter kinds.
func (r *Registry) Kinds() []string {
	out := make([]string, 0, len(r.emitters))
	for k := range r.emitters {
		out = append(out, k)
	}
	return out
}
