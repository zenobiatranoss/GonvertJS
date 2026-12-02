package values

// IsKind reports whether value has kind.
func (v Value) IsKind(kind Kind) bool { return v.Kind == kind }
