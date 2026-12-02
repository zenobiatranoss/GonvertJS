package diagrams

// ByFormat returns diagrams with the given format.
func ByFormat(items []Diagram, format string) []Diagram {
	var out []Diagram
	for _, item := range items {
		if item.Format == format {
			out = append(out, item)
		}
	}
	return out
}
