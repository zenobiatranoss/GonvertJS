package maintenance

// ByOwner returns tasks for an owner.
func ByOwner(items []Task, owner string) []Task {
	var out []Task
	for _, item := range items {
		if item.Owner == owner {
			out = append(out, item)
		}
	}
	return out
}
