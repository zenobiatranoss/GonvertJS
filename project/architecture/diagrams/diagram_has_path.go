package diagrams

// HasPath reports whether diagram has path.
func (d Diagram) HasPath() bool { return d.Path != "" }
