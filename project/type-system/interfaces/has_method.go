package interfaces

// HasMethod reports whether a method exists (wrapper for Has).
func (s MethodSet) HasMethod(name string) bool { return s.Has(name) }
