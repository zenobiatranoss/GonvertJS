package support

// ByChannel returns requests for a channel.
func ByChannel(items []Request, channel string) []Request {
	var out []Request
	for _, item := range items {
		if item.Channel == channel {
			out = append(out, item)
		}
	}
	return out
}
