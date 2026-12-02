package incidents

// ByStatus returns incidents with the given status.
func (l *Log) ByStatus(status string) []Incident {
	var out []Incident
	for _, item := range l.items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}
