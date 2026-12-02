package guides

// HasTitlePath reports whether guide has title and path.
func (g Guide) HasTitlePath() bool { return g.Title != "" && g.Path != "" }
