package shims

// Coverage describes shim symbol coverage.
type Coverage struct {
	Package string
	Total   int
	Shimmed int
}
