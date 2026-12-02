package maintenance

// Task describes a maintenance task.
type Task struct {
	Name     string
	Schedule string
	Owner    string
}
