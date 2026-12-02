package emitters

// Context carries state during emission.
type Context struct {
	PackageName string
	FileName    string
	Indent      int
}
