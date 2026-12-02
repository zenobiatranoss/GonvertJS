package incidents

// BySeverity returns incidents with severity.
func (l *Log) BySeverity(severity string) []Incident {
	var out []Incident
	for _, item := range l.items {
		if item.Severity == severity {
			out = append(out, item)
		}
	}
	return out
}
