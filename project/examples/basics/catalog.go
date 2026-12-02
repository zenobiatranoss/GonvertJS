package basics

// Catalog returns basic examples.
func Catalog() []Example {
	return []Example{
		{Name: "hello", Path: "examples/hello_world", Description: "Basic hello world"},
		{Name: "values", Path: "examples/basics/values", Description: "Basic values"},
	}
}
