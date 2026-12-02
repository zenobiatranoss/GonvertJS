package lowering

import "fmt"

// Context carries state shared by lowering passes.
type Context struct {
	PackageName string
	FileName    string
	TempCounter int
}

// NextTemp returns a deterministic temporary identifier.
func (c *Context) NextTemp(prefix string) string {
	c.TempCounter++
	if prefix == "" {
		prefix = "tmp"
	}
	return fmt.Sprintf("%s%d", prefix, c.TempCounter)
}
