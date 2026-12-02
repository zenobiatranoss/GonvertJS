package corpus

// IsZero reports whether result is zero.
func (r Result) IsZero() bool {
	return r.Name == "" && !r.Passed && r.DurationMS == 0 && r.Message == ""
}
