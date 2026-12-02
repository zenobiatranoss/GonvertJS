package javascript

// IsZero reports whether source file is zero.
func (s SourceFile) IsZero() bool { return s.Path == "" && s.Code == "" && s.Map == "" }
