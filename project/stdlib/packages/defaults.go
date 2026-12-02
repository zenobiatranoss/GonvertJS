package packages

// DefaultStatuses returns a seeded stdlib support catalog.
// Status values are blueprint-level and should be reconciled with compiler support data.
func DefaultStatuses() []PackageStatus {
	names := []string{
		"bufio", "bytes", "cmp", "context", "crypto", "crypto/aes", "crypto/cipher", "crypto/md5",
		"crypto/rand", "crypto/sha1", "crypto/sha256", "crypto/sha512", "encoding", "encoding/base64",
		"encoding/binary", "encoding/csv", "encoding/hex", "encoding/json", "encoding/xml", "errors",
		"flag", "fmt", "hash", "hash/adler32", "hash/crc32", "hash/crc64", "hash/fnv", "html",
		"html/template", "image", "image/color", "io", "io/fs", "log", "maps", "math", "math/big",
		"math/bits", "math/cmplx", "math/rand", "net", "net/http", "net/url", "os", "path",
		"path/filepath", "reflect", "regexp", "regexp/syntax", "slices", "sort", "strconv", "strings",
		"sync", "sync/atomic", "syscall", "syscall/js", "text/template", "time", "unicode", "unicode/utf8",
	}
	out := make([]PackageStatus, 0, len(names))
	for _, name := range names {
		out = append(out, PackageStatus{Name: name, Status: StatusPartial, Notes: "Blueprint status; reconcile with compiler support registry."})
	}
	return out
}
