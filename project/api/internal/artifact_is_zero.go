package internal

// IsZero reports whether artifact is zero.
func (a Artifact) IsZero() bool { return a.Stage == "" && a.Name == "" && len(a.Data) == 0 }
