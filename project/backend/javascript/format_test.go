package javascript

import "testing"

func TestParseModuleFormat(t *testing.T) {
	if f, ok := ParseModuleFormat("commonjs"); !ok || f != FormatCommonJS {
		t.Fatalf("%v %v", f, ok)
	}
	if _, ok := ParseModuleFormat("bad"); ok {
		t.Fatal("expected false")
	}
}
