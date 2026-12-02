package flaketriage

// Open returns flakes with open status.
func Open(items []Flake) []Flake {
	var out []Flake
	for _, item := range items {
		if item.Status == string(StatusOpen) {
			out = append(out, item)
		}
	}
	return out
}
