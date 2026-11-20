package integration_test

import "testing"

func TestTestingFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"flag"
	"fmt"
	"regexp"
	"testing"
)

func main() {
	testing.Init()
	flag.Parse()
	matcher := func(pattern, name string) (bool, error) {
		return regexp.MatchString(pattern, name)
	}

	fmt.Println("tests", testing.RunTests(matcher, []testing.InternalTest{
		{Name: "ok", F: func(t *testing.T) {}},
	}))
	testing.RunBenchmarks(matcher, []testing.InternalBenchmark{})
	fmt.Println("examples", testing.RunExamples(matcher, []testing.InternalExample{}))

	fmt.Println("cover", fmt.Sprintf("%q", testing.CoverMode()), testing.Coverage(), testing.Testing())
	fmt.Println("allocs", testing.AllocsPerRun(3, func() {}))

	result := testing.Benchmark(func(b *testing.B) {})
	fmt.Println("benchmark", result.N > 0, result.T >= 0, result.Bytes, result.MemAllocs, result.MemBytes)

	testing.RegisterCover(testing.Cover{
		Mode:            "set",
		CoveredPackages: "example.com/p",
		Counters:        map[string][]uint32{"a.go": {1}},
		Blocks: map[string][]testing.CoverBlock{
			"a.go": {{Line0: 1, Col0: 2, Line1: 3, Col1: 4, Stmts: 5}},
		},
	})
	var block testing.CoverBlock
	fmt.Println("block", block.Line0, block.Col0, block.Line1, block.Col1, block.Stmts)

	var pb testing.PB
	if false {
		fmt.Println(pb.Next())
	}
	_ = pb
	var target testing.InternalFuzzTarget
	fmt.Println("fuzz", target.Name, target.Fn == nil)
}`)
}
