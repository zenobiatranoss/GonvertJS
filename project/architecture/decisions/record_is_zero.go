package decisions

// IsZero reports whether record is zero.
func (r Record) IsZero() bool { return r.ID == "" && r.Title == "" && r.Status == "" }
