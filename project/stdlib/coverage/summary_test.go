package coverage

import "testing"

func TestSummary(t *testing.T) {
	s := Summary{Entries: []Entry{{Package: "fmt", Covered: 3, Total: 4}, {Package: "io", Covered: 1, Total: 2}}}
	c, total := s.TotalCoverage()
	if c != 4 || total != 6 {
		t.Fatalf("got %d/%d", c, total)
	}
	if got := FormatPercent(c, total); got == "" {
		t.Fatal("expected percent")
	}
}
