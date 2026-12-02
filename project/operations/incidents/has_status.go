package incidents

// HasStatus reports whether any incident has status.
func (l *Log) HasStatus(status string) bool {
	for _, item := range l.items {
		if item.Status == status {
			return true
		}
	}
	return false
}
