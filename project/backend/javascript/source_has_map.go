package javascript

// HasMap reports whether source file has a map.
func (s SourceFile) HasMap() bool { return s.Map != "" }
