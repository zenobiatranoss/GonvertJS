package decisions

// IsAccepted reports whether record is accepted.
func (r Record) IsAccepted() bool { return r.Status == StatusAccepted }
