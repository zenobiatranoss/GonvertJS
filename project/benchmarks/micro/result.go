package micro

// Result captures a micro benchmark result.
type Result struct {
	Name        string
	NsPerOp     int64
	BytesPerOp  int64
	AllocsPerOp int64
}
