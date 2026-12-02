package migration

// StepNames returns step descriptions/IDs as from->to.
func StepNames(items []Step) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.From+"->"+item.To)
	}
	return out
}
