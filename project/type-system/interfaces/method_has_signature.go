package interfaces

// HasSignature reports whether method has signature.
func (m Method) HasSignature() bool { return m.Signature != "" }
