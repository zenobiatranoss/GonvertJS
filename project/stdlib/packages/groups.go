package packages

// Group is a named stdlib package group.
type Group struct {
	Name     string
	Packages []string
}

// DefaultGroups returns common stdlib package groups.
func DefaultGroups() []Group {
	return []Group{
		{Name: "core", Packages: []string{"errors", "fmt", "io", "strconv", "strings", "bytes"}},
		{Name: "collections", Packages: []string{"slices", "maps", "sort", "container/list"}},
		{Name: "concurrency", Packages: []string{"sync", "sync/atomic", "context"}},
		{Name: "encoding", Packages: []string{"encoding/json", "encoding/xml", "encoding/csv", "encoding/binary"}},
		{Name: "runtime", Packages: []string{"reflect", "runtime", "time", "math", "math/rand"}},
		{Name: "network", Packages: []string{"net", "net/http", "net/url"}},
	}
}
