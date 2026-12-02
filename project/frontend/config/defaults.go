package config

// Default returns the default compiler configuration.
func Default() Config {
	return Config{
		ModuleFormat: "commonjs",
		SourceMap:    false,
		Strict:       true,
	}
}
