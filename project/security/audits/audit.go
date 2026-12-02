package audits

// Audit describes a security audit.
type Audit struct {
	ID      string
	Scope   string
	Status  string
	Summary string
}
