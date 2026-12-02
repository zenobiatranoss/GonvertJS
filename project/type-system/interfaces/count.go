package interfaces

// Count returns method count.
func (s MethodSet) Count() int { return len(s.Methods) }
