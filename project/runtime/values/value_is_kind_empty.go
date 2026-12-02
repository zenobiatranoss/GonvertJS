package values

// IsEmpty reports whether value has no kind.
func (v Value) IsEmpty() bool { return v.Kind == "" }
