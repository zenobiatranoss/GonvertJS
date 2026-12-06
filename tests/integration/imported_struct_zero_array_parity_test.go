package integration_test

import "testing"

func TestImportedStructZeroArrayParity(t *testing.T) {
	source := `package main
import (
	"fmt"
	"net/http"
)
func main() {
	var a [2]http.Cookie
	fmt.Println(a[0].Name == "")
	fmt.Println(a[0].MaxAge)
	fmt.Println(a[1].Name == "")
}
`
	runParityTest(t, source)
}
