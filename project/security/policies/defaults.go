package policies

// DefaultPolicies returns baseline security policies.
func DefaultPolicies() []Policy {
	return []Policy{
		{Name: "no-secrets-in-repo", Description: "Do not commit secrets or credentials.", Enforced: true},
		{Name: "dependency-review", Description: "Review dependency changes for security impact.", Enforced: true},
		{Name: "input-validation", Description: "Validate untrusted inputs at boundaries.", Enforced: true},
	}
}
