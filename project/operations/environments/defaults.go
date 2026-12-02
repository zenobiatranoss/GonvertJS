package environments

// DefaultEnvironments returns common compiler target environments.
func DefaultEnvironments() []Environment {
	return []Environment{
		{Name: "node-lts", Platform: "node", Version: "lts"},
		{Name: "browser-modern", Platform: "browser", Version: "modern"},
		{Name: "deno-stable", Platform: "deno", Version: "stable"},
	}
}
