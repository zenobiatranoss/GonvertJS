package config

// Loader loads configuration from a source.
type Loader interface {
	Load(path string) (Config, error)
}
