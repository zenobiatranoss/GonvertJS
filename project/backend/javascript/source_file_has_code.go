package javascript

// HasCode reports whether source file has code.
func (s SourceFile) HasCode() bool { return s.Code != "" }
