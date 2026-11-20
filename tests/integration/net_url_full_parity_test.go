package integration_test

import "testing"

func TestURLPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/url"
)

func main() {
	user := url.User("alice")
	password, hasPassword := user.Password()
	fmt.Println(user.String(), user.Username(), password, hasPassword)

	passwordUser := url.UserPassword("bob", "secret")
	password, hasPassword = passwordUser.Password()
	fmt.Println(passwordUser.String(), passwordUser.Username(), password, hasPassword)

	escapeErr := url.EscapeError("%zz")
	fmt.Println(escapeErr, escapeErr.Error())

	var invalidHost *url.InvalidHostError
	var urlErr *url.Error
	var values url.Values
	fmt.Println(invalidHost == nil, urlErr == nil, values == nil)

	values = url.Values{}
	values.Set("a", "b")
	values.Add("a", "c")
	fmt.Println(values.Encode(), values.Get("a"), values.Has("a"))
	fmt.Printf("%T %T %T %T\n", user, escapeErr, invalidHost, values)

	_, parseErr := url.Parse("http://[::1")
	fmt.Printf("%T %v\n", parseErr, parseErr)

	if urlErr, ok := parseErr.(*url.Error); ok {
		fmt.Println(urlErr.Op, urlErr.URL, urlErr.Error())
	}
}
`)
}

func TestURLHostErrorParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/url"
)

func main() {
	for _, raw := range []string{
		"http://[::1",
		"http://::1]",
		"http://[gg]",
		"http://[::1]x",
		"http://exa mple.com",
		"http://host:abc",
		"http://host:",
	} {
		_, err := url.Parse(raw)
		fmt.Printf("%s -> %v\n", raw, err)
	}
}
`)
}
