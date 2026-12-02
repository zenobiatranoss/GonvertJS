package corpus

// Result captures a corpus benchmark result.
type Result struct {
	Name       string
	Passed     bool
	DurationMS int64
	Message    string
}
