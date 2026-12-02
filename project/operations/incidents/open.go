package incidents

// Open returns incidents that are not resolved.
func (l *Log) Open() []Incident {
	var out []Incident
	for _, item := range l.items {
		if item.Status != "resolved" {
			out = append(out, item)
		}
	}
	return out
}
