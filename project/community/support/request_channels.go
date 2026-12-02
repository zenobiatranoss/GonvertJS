package support

// RequestChannels returns unique request channels.
func RequestChannels(items []Request) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item.Channel != "" && !seen[item.Channel] {
			seen[item.Channel] = true
			out = append(out, item.Channel)
		}
	}
	return out
}
