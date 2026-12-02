package javascript

// HasSourceMap reports whether a source file has a map.
func (s SourceFile) HasSourceMap() bool { return s.Map != "" }
