package guides

// HasTopic reports whether guide has topic.
func (g Guide) HasTopic() bool { return g.Topic != "" }
