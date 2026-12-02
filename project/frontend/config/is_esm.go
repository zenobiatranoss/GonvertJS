package config

// IsESM reports whether the module format is esm.
func (c Config) IsESM() bool { return c.ModuleFormat == "esm" }
