package interop

// HasPackage reports whether binding has package.
func (b Binding) HasPackage() bool { return b.Package != "" }
