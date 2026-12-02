package coverage

// Above returns reports at or above minimum percent.
func Above(items []Report, minimum float64) []Report {
	var out []Report
	for _, item := range items {
		if item.Percent >= minimum {
			out = append(out, item)
		}
	}
	return out
}
