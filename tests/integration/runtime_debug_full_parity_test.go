package integration_test

import "testing"

func TestRuntimeDebugFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	var stats debug.GCStats
	debug.ReadGCStats(&stats)
	fmt.Println("stats", stats.NumGC, stats.PauseTotal, len(stats.Pause), len(stats.PauseEnd), len(stats.PauseQuantiles))

	fmt.Println("gc", debug.SetGCPercent(80), debug.SetMaxStack(1000000000), debug.SetMaxThreads(10000))
	debug.SetMemoryLimit(1 << 62)
	fmt.Println("fault", debug.SetPanicOnFault(true), debug.SetCrashOutput(nil, debug.CrashOptions{}))
	debug.SetTraceback("none")
	debug.FreeOSMemory()
	if false {
		debug.WriteHeapDump(0)
	}
	fmt.Println("stack", len(debug.Stack()) > 0)

	info, ok := debug.ReadBuildInfo()
	fmt.Println("build", ok, info.Path, info.Main.Path, len(info.Deps))

	data := "path\texample.com/cmd\nmod\texample.com/main\tv1.0.0\th1:sum=\ndep\texample.com/lib\tv1.2.3\th1:abc=\n=>\texample.com/local\tv0.0.0\th1:rep=\nbuild\tkey=value\nbuild\t\"a b\"=\"c d\"\n"
	parsed, err := debug.ParseBuildInfo(data)
	fmt.Println("parse", err)
	fmt.Println("parsed", parsed.Path, parsed.Main.Path, parsed.Main.Sum, parsed.Deps[0].Path, parsed.Deps[0].Replace.Path, len(parsed.Settings), parsed.Settings[0].Key, parsed.Settings[1].Value)
	fmt.Printf("string %q\n", parsed.String())

	_, err = debug.ParseBuildInfo("mod\tbad\n")
	fmt.Println("parse error", err)
}`)
}
