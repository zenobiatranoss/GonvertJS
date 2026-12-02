package flaketriage

// Reasons returns flake reasons.
func Reasons(items []Flake) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Reason)
	}
	return out
}
