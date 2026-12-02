package coverage

// Below returns reports below minimum percent.
func Below(items []Report, minimum float64) []Report {
	var out []Report
	for _, item := range items {
		if item.Percent < minimum {
			out = append(out, item)
		}
	}
	return out
}
