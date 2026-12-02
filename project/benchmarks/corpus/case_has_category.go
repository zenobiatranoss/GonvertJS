package corpus

// HasCategory reports whether case has category.
func (c Case) HasCategory() bool { return c.Category != "" }
