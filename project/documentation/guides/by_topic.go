package guides

// ByTopic returns guides for a topic.
func ByTopic(items []Guide, topic string) []Guide {
	var out []Guide
	for _, item := range items {
		if item.Topic == topic {
			out = append(out, item)
		}
	}
	return out
}
