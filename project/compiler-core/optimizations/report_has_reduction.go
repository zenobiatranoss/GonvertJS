package optimizations

// HasReduction reports whether bytes were reduced.
func (r Report) HasReduction() bool { return r.BytesAfter < r.BytesBefore }
