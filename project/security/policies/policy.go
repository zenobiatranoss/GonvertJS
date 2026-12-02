package policies

// Policy describes a security policy.
type Policy struct {
	Name        string
	Description string
	Enforced    bool
}
