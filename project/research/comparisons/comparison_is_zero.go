package comparisons

// IsZero reports whether comparison is zero.
func (c Comparison) IsZero() bool {
	return c.Subject == "" && c.OptionA == "" && c.OptionB == "" && c.Outcome == ""
}
