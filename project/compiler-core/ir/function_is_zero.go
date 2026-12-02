package ir

// IsZero reports whether function is zero.
func (f Function) IsZero() bool { return f.Name == "" }
