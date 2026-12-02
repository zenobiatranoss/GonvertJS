package codegen

// HasSourceMap reports whether output includes a source map.
func (o Output) HasSourceMap() bool { return len(o.SourceMap) > 0 }
