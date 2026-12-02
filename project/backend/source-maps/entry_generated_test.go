package sourcemaps

import "testing"

func TestEntryGenerated(t *testing.T) {
	e := Entry{GeneratedLine: 3}
	if e.GeneratedLine != 3 {
		t.Fatalf("%#v", e)
	}
}
