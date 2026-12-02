package checklists

// Item is a quality checklist item.
type Item struct {
	Label    string
	Required bool
	Done     bool
}
