package coverage

// IsZero reports whether the report has no data.
func (r Report) IsZero() bool { return r.Name == "" && r.Percent == 0 }
