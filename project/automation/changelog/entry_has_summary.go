package changelog

// HasSummary reports whether entry has summary.
func (e Entry) HasSummary() bool { return e.Summary != "" }
