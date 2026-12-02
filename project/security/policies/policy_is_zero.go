package policies

// IsZero reports whether policy is zero.
func (p Policy) IsZero() bool { return p.Name == "" && p.Description == "" }
