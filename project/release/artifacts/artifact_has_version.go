package artifacts

// HasVersion reports whether artifact has version.
func (a Artifact) HasVersion() bool { return a.Version != "" }
