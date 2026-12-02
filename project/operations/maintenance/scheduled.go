package maintenance

// Scheduled returns tasks with a non-empty schedule.
func Scheduled(items []Task) []Task {
	var out []Task
	for _, item := range items {
		if item.Schedule != "" {
			out = append(out, item)
		}
	}
	return out
}
