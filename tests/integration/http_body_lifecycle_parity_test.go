package integration_test

import "testing"

// NewRequest measures a body without taking it away from the reader it was
// given. The request keeps that reader, so a program can still read and close
// it afterward, and a body that can be replayed has a GetBody to replay it.
func TestHTTPNewRequestKeepsBodyAndReplaysIt(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type counted struct {
	left string
}

func (c *counted) Read(p []byte) (int, error) {
	if c.left == "" {
		return 0, io.EOF
	}

	n := copy(p, c.left)
	c.left = c.left[n:]

	return n, nil
}

func readAll(reader io.Reader) string {
	all, _ := io.ReadAll(reader)

	return string(all)
}

func show(name string, body io.Reader) {
	request, err := http.NewRequest("POST", "http://example.com/", body)
	fmt.Println(name, err, request.ContentLength, readAll(request.Body))
	fmt.Println(name, "close", request.Body.Close())
}

func main() {
	show("string", strings.NewReader("abc"))
	show("bytes-reader", bytes.NewReader([]byte("def")))
	show("buffer", bytes.NewBufferString("ghi"))

	request, _ := http.NewRequest("POST", "http://example.com/", strings.NewReader("abc"))
	again, err := request.GetBody()
	fmt.Println("get-body", err, readAll(again))

	custom, _ := http.NewRequest("POST", "http://example.com/", &counted{left: "xyz"})
	fmt.Println("custom", custom.ContentLength, readAll(custom.Body))
}
`)
}

// The response a recorder produces carries a real body, so a program can read
// and close it the way it would read and close any other HTTP response body.
// A header is a named map whose methods live on the header object, so both a
// literal and a make of one must carry those methods. Adding and setting values
// reaches both the getter and the list of values, and a clone is a snapshot
// that can change without reaching the header it came from.
func TestHTTPHeaderLiteralAndMakeKeepMethods(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/http"
)

func show(name string, header http.Header) {
	fmt.Println(name, header.Get("X-A"), header.Values("X-A"), header.Get("X-B"))

	clone := header.Clone()
	fmt.Println(name, "clone", clone.Get("X-A"), clone.Values("X-A"), clone.Get("X-B"))

	clone.Set("X-A", "z")
	fmt.Println(name, "after", header.Get("X-A"), header.Values("X-A"), clone.Get("X-A"), clone.Values("X-A"))
}

func main() {
	literal := http.Header{}
	literal.Add("X-A", "a")
	literal.Add("X-A", "b")
	literal.Set("X-B", "c")
	show("literal", literal)

	made := make(http.Header)
	made.Add("X-A", "a")
	made.Add("X-A", "b")
	made.Set("X-B", "c")
	show("make", made)
}
`)
}

func TestHttptestRecorderResultBodyIsReadable(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo", r.FormValue("a"))
		w.WriteHeader(201)
		fmt.Fprintf(w, "%s:%s", r.Method, body)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/submit?a=7", strings.NewReader("payload"))
	mux.ServeHTTP(recorder, request)

	fmt.Println("recorder", recorder.Code, recorder.Header().Get("X-Echo"), recorder.Body.String(), recorder.Body.Len())

	response := recorder.Result()
	fmt.Println("result", response.Status, response.StatusCode, response.Proto, response.ContentLength, response.Header.Get("X-Echo"))

	body, err := io.ReadAll(response.Body)
	fmt.Println("result-body", string(body), err)
	fmt.Println("result-close", response.Body.Close())
}
`)
}
