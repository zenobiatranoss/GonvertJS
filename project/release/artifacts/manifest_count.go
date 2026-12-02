package artifacts

// Count returns artifact count.
func (m *Manifest) Count() int { return len(m.items) }
