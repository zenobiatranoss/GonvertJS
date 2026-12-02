package audits

// IsZero reports whether audit is zero.
func (a Audit) IsZero() bool { return a.ID == "" && a.Scope == "" && a.Status == "" && a.Summary == "" }
