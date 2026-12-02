package internal

// HasData reports whether artifact has data.
func (a Artifact) HasData() bool { return len(a.Data) > 0 }
