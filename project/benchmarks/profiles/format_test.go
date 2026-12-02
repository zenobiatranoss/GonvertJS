package profiles

import "testing"

func TestFormats(t *testing.T) {
	if FormatPprof == "" || FormatJSON == "" || FormatText == "" {
		t.Fatal("empty format")
	}
}
