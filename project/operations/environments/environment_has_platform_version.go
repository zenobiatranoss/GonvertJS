package environments

// HasPlatformVersion reports whether environment has platform and version.
func (e Environment) HasPlatformVersion() bool { return e.Platform != "" && e.Version != "" }
