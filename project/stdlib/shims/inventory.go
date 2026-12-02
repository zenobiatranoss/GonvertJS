package shims

// Inventory describes shim coverage for a package.
type Inventory struct {
	Package  string
	Required []string
	Provided []string
}

// Missing returns required symbols that are not provided.
func (i Inventory) Missing() []string {
	provided := map[string]bool{}
	for _, s := range i.Provided {
		provided[s] = true
	}
	var missing []string
	for _, s := range i.Required {
		if !provided[s] {
			missing = append(missing, s)
		}
	}
	return missing
}
