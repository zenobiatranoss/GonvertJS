package emitters

// WithIndent returns a copy with indent set.
func (c Context) WithIndent(indent int) Context {
	c.Indent = indent
	return c
}
