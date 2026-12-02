package shims

// Shim describes a JavaScript shim for a Go stdlib package.
type Shim struct {
	Package string
	File    string
	Symbols []string
}
