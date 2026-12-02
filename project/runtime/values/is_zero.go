package values

// IsZero reports whether the value is the zero Kind.
func (v Value) IsZero() bool { return v.Kind == "" }
