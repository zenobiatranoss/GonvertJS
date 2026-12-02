package tutorials

// ByLevel returns tutorials for a level.
func ByLevel(items []Tutorial, level string) []Tutorial {
	var out []Tutorial
	for _, item := range items {
		if item.Level == level {
			out = append(out, item)
		}
	}
	return out
}
