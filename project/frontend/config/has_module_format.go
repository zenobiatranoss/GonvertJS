package config

// HasModuleFormat reports whether module format is set.
func (c Config) HasModuleFormat() bool { return c.ModuleFormat != "" }
