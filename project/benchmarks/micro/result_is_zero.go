package micro

// IsZero reports whether result is zero.
func (r Result) IsZero() bool {
	return r.Name == "" && r.NsPerOp == 0 && r.BytesPerOp == 0 && r.AllocsPerOp == 0
}
