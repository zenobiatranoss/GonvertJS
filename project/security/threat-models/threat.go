package threatmodels

// Threat describes a security threat.
type Threat struct {
	ID          string
	Asset       string
	Description string
	Mitigation  string
}
