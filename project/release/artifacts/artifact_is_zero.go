package artifacts

// IsZero reports whether artifact is zero.
func (a Artifact) IsZero() bool { return a.Name == "" && a.Version == "" && a.Path == "" }
