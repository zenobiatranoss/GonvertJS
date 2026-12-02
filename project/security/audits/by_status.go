package audits

// ByStatus returns audits with the given status.
func ByStatus(items []Audit, status string) []Audit {
	var out []Audit
	for _, item := range items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}
