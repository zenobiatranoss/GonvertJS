package migration

// Step describes a migration step.
type Step struct {
	From        string
	To          string
	Description string
}
