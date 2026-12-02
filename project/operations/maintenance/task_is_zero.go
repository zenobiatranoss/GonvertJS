package maintenance

// IsZero reports whether task is zero.
func (t Task) IsZero() bool { return t.Name == "" && t.Schedule == "" && t.Owner == "" }
