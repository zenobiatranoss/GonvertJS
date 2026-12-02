package web

// Catalog returns web examples.
func Catalog() []Example {
	return []Example{{Name: "http", Path: "examples/web/http", Description: "HTTP example"}}
}
