package interfaces

// HasMissing reports whether any methods are missing.
func (r SatisfactionResult) HasMissing() bool { return len(r.Missing) > 0 }
