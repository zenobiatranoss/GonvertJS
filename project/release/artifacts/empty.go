package artifacts

// Empty reports whether manifest is empty.
func (m *Manifest) Empty() bool { return len(m.items) == 0 }
