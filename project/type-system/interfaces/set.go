package interfaces

// MethodSet is a named collection of methods.
type MethodSet struct {
	Methods []Method
}

// Has reports whether the set contains a method name.
func (s MethodSet) Has(name string) bool {
	for _, m := range s.Methods {
		if m.Name == name {
			return true
		}
	}
	return false
}
