package ci

// WorkflowNames returns workflow names.
func WorkflowNames(workflows []Workflow) []string {
	out := make([]string, 0, len(workflows))
	for _, w := range workflows {
		out = append(out, w.Name)
	}
	return out
}
