package coverage

// Valid reports whether threshold is non-negative.
func (t Threshold) Valid() bool { return t.Minimum >= 0 }
