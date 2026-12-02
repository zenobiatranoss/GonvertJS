package codegen

// UnitNames returns unit package names.
func UnitNames(items []Unit) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Package)
	}
	return out
}
