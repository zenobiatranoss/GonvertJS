package flaketriage

// CountOpen returns the number of open flakes.
func CountOpen(items []Flake) int { return len(Open(items)) }
