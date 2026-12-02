package incidents

// Incident describes an operational incident.
type Incident struct {
	ID       string
	Title    string
	Severity string
	Status   string
}
