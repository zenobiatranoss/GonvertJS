package codegen

// Import describes a generated JavaScript import.
type Import struct {
	Module string
	Name   string
	Alias  string
}
