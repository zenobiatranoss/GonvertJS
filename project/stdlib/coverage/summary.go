package coverage

// Summary aggregates stdlib coverage entries.
type Summary struct {
	Entries []Entry
}

// TotalCoverage returns covered and total counts.
func (s Summary) TotalCoverage() (covered int, total int) {
	for _, e := range s.Entries {
		covered += e.Covered
		total += e.Total
	}
	return covered, total
}
