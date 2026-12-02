package packages

// HasNotes reports whether package status has notes.
func (p PackageStatus) HasNotes() bool { return p.Notes != "" }
