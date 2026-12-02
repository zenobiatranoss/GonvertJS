package interfaces

// MissingCount returns missing method count.
func (r SatisfactionResult) MissingCount() int { return len(r.Missing) }
