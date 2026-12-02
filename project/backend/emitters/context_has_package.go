package emitters

// HasPackageName reports whether context has package name.
func (c Context) HasPackageName() bool { return c.PackageName != "" }
