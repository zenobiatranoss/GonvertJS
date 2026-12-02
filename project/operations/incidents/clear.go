package incidents

// Clear removes all incidents.
func (l *Log) Clear() { l.items = nil }
