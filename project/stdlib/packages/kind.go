package packages

// Kind classifies a stdlib package.
type Kind string

const (
	KindCore     Kind = "core"
	KindEncoding Kind = "encoding"
	KindCrypto   Kind = "crypto"
	KindNetwork  Kind = "network"
	KindSystem   Kind = "system"
	KindRuntime  Kind = "runtime"
	KindTesting  Kind = "testing"
	KindOther    Kind = "other"
)
