package linters

// DefaultRules returns default lint rules.
func DefaultRules() []Rule {
	return []Rule{{Name: "no-secrets", Description: "Avoid committing secrets", Enabled: true}}
}
