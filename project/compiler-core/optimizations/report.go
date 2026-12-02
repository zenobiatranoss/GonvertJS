package optimizations

// Report summarizes an optimization pass result.
type Report struct {
	Pass        string
	BytesBefore int
	BytesAfter  int
	Changed     bool
}
