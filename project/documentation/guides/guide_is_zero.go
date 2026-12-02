package guides

// IsZero reports whether guide is zero.
func (g Guide) IsZero() bool { return g.Title == "" && g.Path == "" && g.Topic == "" }
