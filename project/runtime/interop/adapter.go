package interop

// Adapter provides host-specific behavior.
type Adapter interface {
	Host() Host
	Supports(symbol string) bool
}
