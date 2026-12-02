package optimizations

// Reduction reports bytes reduced.
func (r Report) Reduction() int { return r.BytesBefore - r.BytesAfter }
