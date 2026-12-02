package values

// IsString reports whether value kind is string.
func (v Value) IsString() bool { return v.Kind == KindString }
