package parity

// Passed returns passed results.
func Passed(items []Result) []Result {
	var out []Result
	for _, item := range items {
		if item.Passed {
			out = append(out, item)
		}
	}
	return out
}
