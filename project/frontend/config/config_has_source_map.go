package config

// HasSourceMap reports whether config enables source maps.
func (c Config) HasSourceMap() bool { return c.SourceMap }
