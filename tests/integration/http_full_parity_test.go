package integration_test

import "testing"

func TestHTTPFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("status", http.StatusOK, http.StatusText(http.StatusTeapot), http.MethodGet, http.MethodPost)
	fmt.Println("layout", http.TimeFormat, fmt.Sprintf("trailer=%q", http.TrailerPrefix))
	fmt.Println("same", http.SameSiteDefaultMode, http.SameSiteLaxMode, http.SameSiteStrictMode, http.SameSiteNoneMode)

	header := http.Header{}
	header.Set("content-type", "text/plain")
	fmt.Println("header", header.Get("Content-Type"))

	request, err := http.NewRequest(http.MethodGet, "https://example.com/a", nil)
	fmt.Println("request", err == nil, request.Method, request.URL.String())

	server := &http.Server{}
	var handler http.Handler
	var jar http.CookieJar
	var round http.RoundTripper
	var filesystem http.FileSystem
	fmt.Println("nil", handler == nil, jar == nil, round == nil, filesystem == nil)
	fmt.Printf("types %T %T %T\n", server, http.Cookie{}, http.Transport{})
}`)
}
