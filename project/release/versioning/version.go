package versioning

import "fmt"

// Version is a semantic version.
type Version struct {
	Major int
	Minor int
	Patch int
}

// String formats the version.
func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }
