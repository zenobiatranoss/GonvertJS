package contracts

// Registry stores compatibility contracts.
type Registry struct {
	items []Contract
}

// Add registers a contract.
func (r *Registry) Add(c Contract) {
	r.items = append(r.items, c)
}

// List returns registered contracts.
func (r *Registry) List() []Contract {
	out := make([]Contract, len(r.items))
	copy(out, r.items)
	return out
}
