package ci

// RequiredGates returns required gates.
func RequiredGates(items []Gate) []Gate {
	var out []Gate
	for _, item := range items {
		if item.Required {
			out = append(out, item)
		}
	}
	return out
}
