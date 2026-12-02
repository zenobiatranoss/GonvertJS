package parity

// Failed returns failed results.
func Failed(items []Result) []Result {
	var out []Result
	for _, item := range items {
		if !item.Passed {
			out = append(out, item)
		}
	}
	return out
}
