package interfaces

// IsZero reports whether method is zero.
func (m Method) IsZero() bool { return m.Name == "" && m.Signature == "" }
