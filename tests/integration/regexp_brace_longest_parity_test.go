package integration_test

import "testing"

func TestRegexpBraceAndLongestParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile("a|ab")
	fmt.Println(re.FindString("ab"))
	re.Longest()
	fmt.Println(re.FindString("ab"))

	for _, p := range []string{"a{1,", "{", "a{,3}", "a{1001}", "a{1000}", "a{2,1}"} {
		r, err := regexp.Compile(p)
		if err != nil {
			fmt.Println(p, "ERR", err)
		} else {
			fmt.Println(p, "OK", r.MatchString(p))
		}
	}
}
`)
}
