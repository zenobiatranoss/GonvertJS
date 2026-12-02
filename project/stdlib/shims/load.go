package shims

// Loader loads shim definitions.
type Loader interface {
	Load() ([]Shim, error)
}
