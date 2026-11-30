package integration_test

import "testing"

func TestHTTPTestFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	fmt.Println("names", httptest.DefaultRemoteAddr, httptest.NewServer != nil, httptest.NewTLSServer != nil, httptest.NewUnstartedServer != nil)

	var server httptest.Server
	fmt.Printf("type %T\n", server)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/probe", nil)
	fmt.Println("existing", recorder.Code, request.Method, request.URL.String())
}`)
}
