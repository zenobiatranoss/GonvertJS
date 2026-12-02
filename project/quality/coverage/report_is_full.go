package coverage

// IsFull reports whether coverage is 100 percent or higher.
func (r Report) IsFull() bool { return r.Percent >= 100 }
