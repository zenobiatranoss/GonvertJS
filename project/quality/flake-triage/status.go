package flaketriage

// Status describes flake triage status.
type Status string

const (
	StatusOpen          Status = "open"
	StatusInvestigating Status = "investigating"
	StatusFixed         Status = "fixed"
	StatusIgnored       Status = "ignored"
)
