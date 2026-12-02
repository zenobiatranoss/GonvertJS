package incidents

// IsZero reports whether incident is zero.
func (i Incident) IsZero() bool {
	return i.ID == "" && i.Title == "" && i.Severity == "" && i.Status == ""
}
