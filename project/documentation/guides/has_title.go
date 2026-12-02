package guides

// HasTitle reports whether guide has title.
func (g Guide) HasTitle() bool { return g.Title != "" }
