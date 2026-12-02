package javascript

import "testing"

func TestModuleFormatString(t *testing.T) {
	if FormatESM.String() != "esm" {
		t.Fatal(FormatESM.String())
	}
}
