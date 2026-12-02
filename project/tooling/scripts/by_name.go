package scripts

// ByName returns a script by name.
func ByName(items []Script, name string) (Script, bool) {
	for _, s := range items {
		if s.Name == name {
			return s, true
		}
	}
	return Script{}, false
}
