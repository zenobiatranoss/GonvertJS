package interop

// HasHost reports whether binding has host.
func (b Binding) HasHost() bool { return b.Host != "" }
