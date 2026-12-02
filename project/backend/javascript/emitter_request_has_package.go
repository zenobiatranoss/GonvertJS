package javascript

// HasPackage reports whether request has package name.
func (r EmitRequest) HasPackage() bool { return r.PackageName != "" }
