package coverage

// Threshold describes a coverage threshold.
type Threshold struct {
	Name    string
	Minimum float64
}

// Pass reports whether the report meets the threshold.
func (t Threshold) Pass(r Report) bool { return r.Percent >= t.Minimum }
