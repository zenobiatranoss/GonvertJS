package optimizations

// IsZero reports whether report is zero.
func (r Report) IsZero() bool {
	return r.Pass == "" && r.BytesBefore == 0 && r.BytesAfter == 0 && !r.Changed
}
