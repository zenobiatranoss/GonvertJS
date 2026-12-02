package javascript

// HasPathAndMap reports whether source file has path and map.
func (s SourceFile) HasPathAndMap() bool { return s.Path != "" && s.Map != "" }
