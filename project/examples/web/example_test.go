package web

import "testing"

func TestExample(t *testing.T) {
	e := Example{Name: "http", Path: "web/http.go", Description: "http demo"}
	if e.Name != "http" {
		t.Fatalf("unexpected: %#v", e)
	}
}
