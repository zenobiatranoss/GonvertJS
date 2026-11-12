package integration_test

import "testing"

func TestRegexpLongestParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"regexp"
)

func main() {
	before := regexp.MustCompile("a|aa")
	fmt.Println(before.FindString("aa"))

	re := regexp.MustCompile("a|aa")
	re.Longest()
	fmt.Println(re.FindString("aa"))
	fmt.Printf("%v %v\n", re.FindStringIndex("aa"), re.FindAllString("aaa", -1))
	fmt.Println(re.Copy().FindString("aa"))

	groups := regexp.MustCompile("(a)|(aa)")
	groups.Longest()
	fmt.Printf("%v %v\n", groups.FindStringSubmatch("aa"), groups.FindStringSubmatchIndex("aa"))
}
`

	requireGoNodeParity(t, source)
}
