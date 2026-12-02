package maintenance

// HasOwner reports whether any task has owner.
func HasOwner(items []Task, owner string) bool {
	for _, item := range items {
		if item.Owner == owner {
			return true
		}
	}
	return false
}
