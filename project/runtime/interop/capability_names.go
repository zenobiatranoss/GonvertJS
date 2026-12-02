package interop

// CapabilityNames returns capability names.
func CapabilityNames(items []Capability) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}
