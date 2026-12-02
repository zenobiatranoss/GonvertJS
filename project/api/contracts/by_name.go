package contracts

// ByName returns a contract by name.
func (r *Registry) ByName(name string) (Contract, bool) {
	for _, item := range r.items {
		if item.Name == name {
			return item, true
		}
	}
	return Contract{}, false
}
