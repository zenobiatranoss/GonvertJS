package specs

// ByStatus returns specs with the given status.
func (r *Registry) ByStatus(status string) []Spec {
	var out []Spec
	for _, item := range r.items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}
