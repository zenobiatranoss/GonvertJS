package experiments

// IsZero reports whether experiment is zero.
func (e Experiment) IsZero() bool { return e.Name == "" && e.Hypothesis == "" && e.Status == "" }
