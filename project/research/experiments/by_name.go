package experiments

// ByName returns an experiment by name.
func ByName(items []Experiment, name string) (Experiment, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return Experiment{}, false
}
