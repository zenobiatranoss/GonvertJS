package config

// IsZero reports whether config is zero.
func (c Config) IsZero() bool { return c.ModuleFormat == "" && !c.SourceMap && !c.Strict }
