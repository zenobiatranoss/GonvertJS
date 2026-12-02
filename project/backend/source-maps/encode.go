package sourcemaps

// Encoder serializes source map entries.
type Encoder interface {
	Encode(entries []Entry) ([]byte, error)
}
