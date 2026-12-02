package micro

// Report summarizes micro benchmark results.
type Report struct {
	Results []Result
}

// Count returns the number of results.
func (r Report) Count() int { return len(r.Results) }
