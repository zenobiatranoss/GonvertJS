package incidents

// CountOpen returns number of non-resolved incidents.
func (l *Log) CountOpen() int { return len(l.Open()) }
