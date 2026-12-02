package generics

// IsZero reports whether instantiation is zero.
func (i Instantiation) IsZero() bool { return i.Name == "" && len(i.Args) == 0 }
