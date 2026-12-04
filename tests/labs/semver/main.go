package main

import (
	"fmt"
	"github.com/Masterminds/semver/v3"
)

func main() {
	v, err := semver.NewVersion("v1.2.3-beta.1+build")
	c, err2 := semver.NewConstraint(">=1.2.0, <2.0.0")
	fmt.Println(v.Major(), v.Minor(), v.Patch(), v.Prerelease(), v.Metadata(), err)
	fmt.Println(c.Check(v), err2)
}
