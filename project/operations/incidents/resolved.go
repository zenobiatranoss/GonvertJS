package incidents

// Resolved returns resolved incidents.
func (l *Log) Resolved() []Incident {
	var out []Incident
	for _, item := range l.items {
		if item.Status == "resolved" {
			out = append(out, item)
		}
	}
	return out
}
