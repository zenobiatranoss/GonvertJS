package flaketriage

// IsOpen reports whether status is open.
func IsOpen(status Status) bool { return status == StatusOpen }
