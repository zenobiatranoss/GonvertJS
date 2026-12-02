package packages

// MatrixEntry is a stdlib support matrix entry.
type MatrixEntry struct {
	Package string
	Status  SupportStatus
	Shim    bool
	Notes   string
}

// BuildMatrix builds a matrix from statuses.
func BuildMatrix(statuses []PackageStatus) []MatrixEntry {
	out := make([]MatrixEntry, 0, len(statuses))
	for _, s := range statuses {
		out = append(out, MatrixEntry{Package: s.Name, Status: s.Status, Shim: s.Status != StatusUnsupported, Notes: s.Notes})
	}
	return out
}
