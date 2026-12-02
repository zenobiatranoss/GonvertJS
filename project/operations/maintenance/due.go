package maintenance

// Due returns tasks with the given schedule.
func Due(items []Task, schedule string) []Task {
	var out []Task
	for _, item := range items {
		if item.Schedule == schedule {
			out = append(out, item)
		}
	}
	return out
}
