package packages

import "testing"

func TestDefaultStatuses(t *testing.T) {
	statuses := DefaultStatuses()
	if len(statuses) == 0 {
		t.Fatal("expected seeded statuses")
	}
	seen := map[string]bool{}
	for _, s := range statuses {
		if s.Name == "" {
			t.Fatal("empty package name")
		}
		if seen[s.Name] {
			t.Fatalf("duplicate package: %s", s.Name)
		}
		seen[s.Name] = true
		if s.Status == "" {
			t.Fatalf("missing status for %s", s.Name)
		}
	}
	for _, name := range []string{"fmt", "reflect", "sync", "net/http"} {
		if !seen[name] {
			t.Fatalf("missing expected package %s", name)
		}
	}
}
