package experiments

// HasStatus reports whether experiment has status.
func (e Experiment) HasStatus() bool { return e.Status != "" }
