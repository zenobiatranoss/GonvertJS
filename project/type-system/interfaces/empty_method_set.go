package interfaces

// IsEmpty reports whether method set is empty.
func (s MethodSet) IsEmpty() bool { return len(s.Methods) == 0 }
