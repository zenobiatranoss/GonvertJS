package diagnostics

// AllSeverities returns all severity values.
func AllSeverities() []Severity {
	return []Severity{SeverityError, SeverityWarning, SeverityInfo}
}
