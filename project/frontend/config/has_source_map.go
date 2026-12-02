package config

// HasSourceMap reports whether source maps are enabled.
func (c Config) HasSourceMap() bool { return c.SourceMap }
