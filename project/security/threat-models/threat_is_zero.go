package threatmodels

// IsZero reports whether threat is zero.
func (t Threat) IsZero() bool {
	return t.ID == "" && t.Asset == "" && t.Description == "" && t.Mitigation == ""
}
