package sourcemaps

import "testing"

func TestBuilder(t *testing.T) {
	var b Builder
	b.Add(Entry{GeneratedLine: 1, GeneratedColumn: 0, SourceFile: "a.go", SourceLine: 1, SourceColumn: 0})
	if len(b.Entries()) != 1 {
		t.Fatal("expected entry")
	}
}
