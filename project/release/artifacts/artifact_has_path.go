package artifacts

// HasPath reports whether artifact has path.
func (a Artifact) HasPath() bool { return a.Path != "" }
