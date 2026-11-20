package integration_test

import "testing"

func TestRuntimeFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("rate", runtime.MemProfileRate)

	empty := runtime.MemStats{}
	fmt.Println("empty", empty.Alloc, empty.TotalAlloc, empty.NumGC)

	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	fmt.Println("stats", stats.Alloc >= 0, stats.TotalAlloc >= 0, stats.Sys >= 0, stats.Lookups >= 0, stats.Mallocs >= 0, stats.Frees >= 0)
	fmt.Println("heap", stats.HeapAlloc >= 0, stats.HeapSys >= 0, stats.HeapIdle >= 0, stats.HeapInuse >= 0, stats.HeapReleased >= 0, stats.HeapObjects >= 0)
	fmt.Println("counts", stats.StackInuse >= 0, stats.StackSys >= 0, stats.NextGC >= 0, stats.LastGC >= 0, stats.PauseTotalNs >= 0, stats.NumGC >= 0, stats.NumForcedGC >= 0)

	var block []runtime.BlockProfileRecord
	n, ok := runtime.BlockProfile(block)
	fmt.Println("block", n, ok, len(block))

	block = make([]runtime.BlockProfileRecord, 1)
	n, ok = runtime.BlockProfile(block)
	blockRecord := block[0]
	fmt.Println("block filled", n, ok, blockRecord.Count, blockRecord.Cycles, len(blockRecord.Stack()))

	var goroutines []runtime.StackRecord
	n, _ = runtime.GoroutineProfile(goroutines)
	fmt.Println("goroutines", n >= 0, len(goroutines))

	var profiles []runtime.MemProfileRecord
	n, _ = runtime.MemProfile(profiles, false)
	fmt.Println("mem profile", n >= 0, len(profiles))

	var mutexes []runtime.BlockProfileRecord
	n, _ = runtime.MutexProfile(mutexes)
	fmt.Println("mutexes", n, ok, len(mutexes))

	var threads []runtime.StackRecord
	n, _ = runtime.ThreadCreateProfile(threads)
	fmt.Println("threads", n >= 0, len(threads))

	var mem runtime.MemProfileRecord
	fmt.Println("mem record", mem.InUseBytes(), mem.InUseObjects(), len(mem.Stack()))

	var stack runtime.StackRecord
	fmt.Println("stack record", len(stack.Stack()))

	value := 1
	cleanup := runtime.AddCleanup(&value, func(number int) {}, 2)
	cleanup.Stop()
	fmt.Println("cleanup done")

	var pinner runtime.Pinner
	pinner.Pin(&value)
	pinner.Unpin()
	fmt.Println("pinner done")

	nilError := &runtime.PanicNilError{}
	var runtimeError runtime.Error = nilError
	fmt.Println("runtime error", nilError.Error(), runtimeError != nil)

	func() {
		defer func() {
			fmt.Println("assertion error", recover())
		}()
		var value interface{} = 1
		_ = value.(string)
	}()

	func() {
		defer func() {
			fmt.Println("cpu", recover())
		}()
		runtime.CPUProfile()
	}()

	if false {
		runtime.StartTrace()
		runtime.StopTrace()
	}
	runtime.SetCgoTraceback(0, nil, nil, nil)
	trace := runtime.ReadTrace()
	fmt.Println("trace", len(trace) >= 0)

	runtime.GC()
	runtime.KeepAlive(value)
	fmt.Println("done")
}`)
}
