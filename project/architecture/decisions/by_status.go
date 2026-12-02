package decisions

// ByStatus returns records with the given status.
func ByStatus(items []Record, status Status) []Record {
	var out []Record
	for _, item := range items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}
