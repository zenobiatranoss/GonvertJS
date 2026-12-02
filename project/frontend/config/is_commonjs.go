package config

// IsCommonJS reports whether the module format is commonjs.
func (c Config) IsCommonJS() bool { return c.ModuleFormat == "commonjs" }
