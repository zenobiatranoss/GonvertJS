package audits

// Finding describes an audit finding.
type Finding struct {
	AuditID  string
	Severity string
	Detail   string
}
