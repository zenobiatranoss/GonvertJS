package comparisons

// HasSubject reports whether comparison has subject.
func (c Comparison) HasSubject() bool { return c.Subject != "" }
