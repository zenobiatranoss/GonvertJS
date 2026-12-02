package interop

// Binding maps a Go symbol to a host implementation.
type Binding struct {
	Package string
	Name    string
	Host    Host
	Symbol  string
}
