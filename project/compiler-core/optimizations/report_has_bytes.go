package optimizations

// HasBytes reports whether report has byte counts.
func (r Report) HasBytes() bool { return r.BytesBefore > 0 || r.BytesAfter > 0 }
