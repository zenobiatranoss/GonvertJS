package packages

// EncodingPackages returns encoding-related package statuses.
func EncodingPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "encoding/json", Status: StatusPartial},
		{Name: "encoding/xml", Status: StatusPartial},
		{Name: "encoding/csv", Status: StatusPartial},
		{Name: "encoding/binary", Status: StatusPartial},
		{Name: "encoding/base64", Status: StatusPartial},
		{Name: "encoding/hex", Status: StatusPartial},
	}
}
