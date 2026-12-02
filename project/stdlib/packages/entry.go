package packages

// Entry is a stdlib package registry entry with ownership metadata.
type Entry struct {
	Status  PackageStatus
	Owner   string
	HasShim bool
}
