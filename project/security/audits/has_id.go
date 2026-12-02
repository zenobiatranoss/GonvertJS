package audits

// HasID reports whether audit ID exists.
func HasID(items []Audit, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}
