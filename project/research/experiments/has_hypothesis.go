package experiments

// HasHypothesis reports whether experiment has hypothesis.
func (e Experiment) HasHypothesis() bool { return e.Hypothesis != "" }
