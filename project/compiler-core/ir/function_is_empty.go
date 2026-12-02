package ir

// IsEmpty reports whether function has no name.
func (f Function) IsEmpty() bool { return f.Name == "" }
