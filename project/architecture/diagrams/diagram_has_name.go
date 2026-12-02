package diagrams

// HasName reports whether diagram has name.
func (d Diagram) HasName() bool { return d.Name != "" }
