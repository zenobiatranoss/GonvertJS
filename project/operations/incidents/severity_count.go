package incidents

// SeverityCount returns count for severity.
func (l *Log) SeverityCount(severity string) int { return len(l.BySeverity(severity)) }
