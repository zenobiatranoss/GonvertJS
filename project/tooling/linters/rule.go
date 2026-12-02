package linters

// Rule describes a lint rule.
type Rule struct {
	Name        string
	Description string
	Enabled     bool
}
