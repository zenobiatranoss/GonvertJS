package governance

// RoleByName returns a role by name.
func RoleByName(items []Role, name string) (Role, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return Role{}, false
}
