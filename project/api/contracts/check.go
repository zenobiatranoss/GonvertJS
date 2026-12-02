package contracts

// CheckResult reports contract compatibility.
type CheckResult struct {
	Contract string
	OK       bool
	Message  string
}
