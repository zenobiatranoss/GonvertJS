package checklists

// NewRun creates a checklist run.
func NewRun(name string, items []Item) Run {
	return Run{Name: name, Items: items}
}
