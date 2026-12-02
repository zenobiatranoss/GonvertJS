package experiments

// HasName reports whether experiment has name.
func (e Experiment) HasName() bool { return e.Name != "" }
