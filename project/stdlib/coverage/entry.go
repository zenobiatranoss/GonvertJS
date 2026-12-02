package coverage

// Entry records stdlib coverage for a package.
type Entry struct {
	Package string
	Covered int
	Total   int
}
