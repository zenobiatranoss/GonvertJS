package interfaces

// Empty reports whether the method set is empty.
func (s MethodSet) Empty() bool { return len(s.Methods) == 0 }
