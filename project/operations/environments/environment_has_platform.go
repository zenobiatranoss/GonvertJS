package environments

// HasPlatform reports whether environment has platform.
func (e Environment) HasPlatform() bool { return e.Platform != "" }
