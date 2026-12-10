package integration_test

import (
	"os"
	"path/filepath"
	"testing"
)

// standard library packages that have no shim are built from go's own source.
// each one is run against go for the same output.
var sourceBuiltPrograms = []struct{ pkg, program string }{
	{"compress/bzip2", `package main

import (
	"bytes"
	"compress/bzip2"
	"encoding/hex"
	"fmt"
	"io"
)

func main() {
	data, _ := hex.DecodeString("425a68393141592653594eece83600000251800010400006449080200031064c4101a7a9a580bb9431f8bb9229c28482776741b0")
	out, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(data)))
	fmt.Println(string(out), err)
}
`},
	{"compress/flate", `package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"strings"
)

func main() {
	var b bytes.Buffer
	w, _ := flate.NewWriter(&b, flate.BestCompression)
	w.Write([]byte(strings.Repeat("hello flate ", 200)))
	w.Close()
	fmt.Println(b.Len(), b.Bytes()[:12])
	out, err := io.ReadAll(flate.NewReader(&b))
	fmt.Println(len(out), err, string(out[:24]))
}
`},
	{"compress/gzip", `package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"strings"
)

func main() {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Name = "a.txt"
	w.Write([]byte(strings.Repeat("gzip me ", 300)))
	w.Close()
	fmt.Println(b.Len(), b.Bytes()[:4])
	r, err := gzip.NewReader(&b)
	fmt.Println(err, r.Name)
	out, err := io.ReadAll(r)
	fmt.Println(len(out), err)
}
`},
	{"compress/zlib", `package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

func main() {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write([]byte("zlib zlib zlib zlib zlib zlib"))
	w.Close()
	fmt.Println(b.Bytes())
	r, err := zlib.NewReader(&b)
	out, _ := io.ReadAll(r)
	fmt.Println(string(out), err)
}
`},
	{"container/ring", `package main

import (
	"container/ring"
	"fmt"
)

func main() {
	r := ring.New(5)
	for i := 0; i < r.Len(); i++ {
		r.Value = i
		r = r.Next()
	}
	r.Do(func(v any) { fmt.Print(v, " ") })
	r.Move(2).Unlink(2)
	fmt.Println(r.Len())
}
`},
	{"encoding/ascii85", `package main

import (
	"encoding/ascii85"
	"fmt"
)

func main() {
	dst := make([]byte, ascii85.MaxEncodedLen(11))
	n := ascii85.Encode(dst, []byte("hello world"))
	fmt.Println(string(dst[:n]))
	out := make([]byte, 20)
	nd, ns, err := ascii85.Decode(out, dst[:n], true)
	fmt.Println(string(out[:nd]), ns, err)
}
`},
	{"encoding/asn1", `package main

import (
	"encoding/asn1"
	"fmt"
)

type T struct {
	A int
	B string
	C []int
}

func main() {
	b, err := asn1.Marshal(T{5, "hi", []int{1, 2, 3}})
	fmt.Println(b, err)
	var t T
	rest, err := asn1.Unmarshal(b, &t)
	fmt.Println(t, len(rest), err)
}
`},
	{"encoding/base32", `package main

import (
	"encoding/base32"
	"fmt"
)

func main() {
	e := base32.StdEncoding.EncodeToString([]byte("hello, world!"))
	fmt.Println(e)
	d, err := base32.StdEncoding.DecodeString(e)
	fmt.Println(string(d), err)
	fmt.Println(base32.HexEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("go2js")))
	_, err = base32.StdEncoding.DecodeString("!!!")
	fmt.Println(err)
}
`},
	{"encoding/pem", `package main

import (
	"encoding/pem"
	"fmt"
)

func main() {
	b := &pem.Block{Type: "TEST", Headers: map[string]string{"A": "b"}, Bytes: []byte("some bytes here, a bit longer than usual so it wraps maybe")}
	out := pem.EncodeToMemory(b)
	fmt.Print(string(out))
	got, rest := pem.Decode(out)
	fmt.Println(got.Type, got.Headers, string(got.Bytes), len(rest))
}
`},
	{"mime/quotedprintable", `package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/quotedprintable"
	"strings"
)

func main() {
	var b bytes.Buffer
	w := quotedprintable.NewWriter(&b)
	w.Write([]byte("héllo = wörld, this line is long enough to be soft wrapped by the writer ok ok ok ok"))
	w.Close()
	fmt.Println(b.String())
	out, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(b.String())))
	fmt.Println(string(out), err)
}
`},
	{"mime", `package main

import (
	"fmt"
	"mime"
)

func main() {
	fmt.Println(mime.TypeByExtension(".html"))
	t, p, err := mime.ParseMediaType("text/html; charset=utf-8; q=0.5")
	fmt.Println(t, p, err)
	fmt.Println(mime.FormatMediaType("attachment", map[string]string{"filename": "a b.txt"}))
	fmt.Println(mime.QEncoding.Encode("utf-8", "héllo"))
	var d mime.WordDecoder
	s, err := d.DecodeHeader("=?utf-8?q?h=C3=A9llo?=")
	fmt.Println(s, err)
}
`},
	{"net/mail", `package main

import (
	"fmt"
	"net/mail"
	"strings"
)

func main() {
	a, err := mail.ParseAddress("Alice Example <alice@example.com>")
	fmt.Println(a.Name, a.Address, err)
	l, err := mail.ParseAddressList("a@x.org, Bob <b@y.org>")
	fmt.Println(len(l), l[1].String(), err)
	m, err := mail.ReadMessage(strings.NewReader("Subject: hi\r\nFrom: a@x.org\r\n\r\nhello"))
	fmt.Println(m.Header.Get("Subject"), err)
	_, err = mail.ParseAddress("not an address")
	fmt.Println(err)
}
`},
	{"net/textproto", `package main

import (
	"bufio"
	"fmt"
	"net/textproto"
	"strings"
)

func main() {
	r := textproto.NewReader(bufio.NewReader(strings.NewReader("Content-Type: text/plain\r\nX-Multi: a\r\n  b\r\nX-Multi: c\r\n\r\nbody")))
	h, err := r.ReadMIMEHeader()
	fmt.Println(h, err)
	fmt.Println(textproto.CanonicalMIMEHeaderKey("x-forwarded-for"))
	fmt.Println(h.Get("x-multi"), h.Values("X-Multi"))
}
`},
}

func TestSourceBuiltStdlibPackages(t *testing.T) {
	for _, tc := range sourceBuiltPrograms {
		t.Run(tc.pkg, func(t *testing.T) {
			dir := t.TempDir()

			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/t\n\ngo 1.24\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(tc.program), 0o644); err != nil {
				t.Fatal(err)
			}

			runParityTestInDir(t, dir)
		})
	}
}
