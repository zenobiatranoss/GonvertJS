package checklists

// Run is a checklist execution.
type Run struct {
	Name  string
	Items []Item
}

// Complete reports whether all required items are done.
func (r Run) Complete() bool {
	for _, item := range r.Items {
		if item.Required && !item.Done {
			return false
		}
	}
	return true
}
