package diagrams

// HasDescription reports whether diagram has description.
func (d Diagram) HasDescription() bool { return d.Description != "" }
