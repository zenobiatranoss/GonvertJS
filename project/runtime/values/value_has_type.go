package values

// HasType reports whether value has type.
func (v Value) HasType() bool { return v.Type != "" }
