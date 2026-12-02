package support

// IsZero reports whether request is zero.
func (r Request) IsZero() bool { return r.Title == "" && r.Channel == "" && r.Details == "" }
