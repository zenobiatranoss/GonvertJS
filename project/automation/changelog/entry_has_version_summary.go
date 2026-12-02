package changelog

// HasVersionSummary reports whether entry has version and summary.
func (e Entry) HasVersionSummary() bool { return e.Version != "" && e.Summary != "" }
