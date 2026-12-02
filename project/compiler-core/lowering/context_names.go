package lowering

// WithFile returns a copy-like context with file metadata set.
func WithFile(pkg, file string) Context {
	return Context{PackageName: pkg, FileName: file}
}
