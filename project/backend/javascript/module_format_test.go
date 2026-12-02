package javascript

import "testing"

func TestFormatValues(t *testing.T) {
	if string(FormatESM) != "esm" {
		t.Fatal(FormatESM)
	}
}
