package incidents

// Count returns incident count.
func (l *Log) Count() int { return len(l.items) }
