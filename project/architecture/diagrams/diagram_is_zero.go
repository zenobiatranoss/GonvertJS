package diagrams

// IsZero reports whether diagram is zero.
func (d Diagram) IsZero() bool {
	return d.Name == "" && d.Format == "" && d.Path == "" && d.Description == ""
}
