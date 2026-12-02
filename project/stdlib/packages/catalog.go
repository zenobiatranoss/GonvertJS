package packages

// DefaultCatalog returns an empty package catalog.
func DefaultCatalog() *Registry {
	return NewRegistry()
}
