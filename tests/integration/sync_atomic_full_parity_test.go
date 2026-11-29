package integration_test

import "testing"

func TestSyncAtomicFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	atom "sync/atomic"
	"unsafe"
)

func main() {
	var i32 int32 = 10
	var u32 uint32 = 10
	var i64 int64 = 10
	var u64 uint64 = 10
	var up uintptr = 10

	fmt.Println("add", atom.AddInt32(&i32, 5), atom.AddUint32(&u32, 5), atom.AddInt64(&i64, 5), atom.AddUint64(&u64, 5), atom.AddUintptr(&up, 5))
	fmt.Println("load", atom.LoadInt32(&i32), atom.LoadUint32(&u32), atom.LoadInt64(&i64), atom.LoadUint64(&u64), atom.LoadUintptr(&up))

	fmt.Println("and", atom.AndInt32(&i32, 12), i32, atom.AndUint32(&u32, 12), u32, atom.AndInt64(&i64, 12), i64, atom.AndUint64(&u64, 12), u64, atom.AndUintptr(&up, 12), up)
	fmt.Println("or", atom.OrInt32(&i32, 3), i32, atom.OrUint32(&u32, 3), u32, atom.OrInt64(&i64, 3), i64, atom.OrUint64(&u64, 3), u64, atom.OrUintptr(&up, 3), up)

	fmt.Println("swap", atom.SwapInt32(&i32, 1), i32, atom.SwapUint32(&u32, 2), u32, atom.SwapInt64(&i64, 3), i64, atom.SwapUint64(&u64, 4), u64, atom.SwapUintptr(&up, 5), up)
	fmt.Println("cas", atom.CompareAndSwapInt32(&i32, 1, 7), i32, atom.CompareAndSwapInt32(&i32, 1, 9), i32)
	fmt.Println("cas u64", atom.CompareAndSwapUint64(&u64, 4, 8), u64, atom.CompareAndSwapUint64(&u64, 4, 9), u64)
	atom.StoreInt32(&i32, 42)
	atom.StoreUint32(&u32, 43)
	atom.StoreInt64(&i64, 44)
	atom.StoreUint64(&u64, 45)
	atom.StoreUintptr(&up, 46)
	fmt.Println("store", i32, u32, i64, u64, up)

	max32 := int32(2147483647)
	fmt.Println("wrap int32", atom.AddInt32(&max32, 1), max32)
	all32 := uint32(4294967295)
	fmt.Println("wrap uint32", atom.AddUint32(&all32, 1), all32)
	negative := int32(-1)
	fmt.Println("mask int32 and", atom.AndInt32(&negative, 15), negative)
	fmt.Println("mask int32 or", atom.OrInt32(&negative, 16), negative)

	var value int = 7
	pointer := unsafe.Pointer(&value)
	fmt.Println("ptr nil", atom.LoadPointer(&pointer) == nil)
	atom.StorePointer(&pointer, unsafe.Pointer(nil))
	fmt.Println("ptr stored nil", atom.LoadPointer(&pointer) == nil)
	fmt.Println("ptr swap nil", atom.SwapPointer(&pointer, unsafe.Pointer(&value)) == nil)
	fmt.Println("ptr loaded", atom.LoadPointer(&pointer) == pointer)
	fmt.Println("ptr cas", atom.CompareAndSwapPointer(&pointer, pointer, unsafe.Pointer(nil)), atom.LoadPointer(&pointer) == nil)

	var typedI32 atom.Int32
	typedI32.Store(3)
	fmt.Println("typed int32", typedI32.Load(), typedI32.Add(2), typedI32.Swap(9), typedI32.CompareAndSwap(8, 11), typedI32.Load())
	var typedI64 atom.Int64
	typedI64.Store(4)
	fmt.Println("typed int64", typedI64.Load(), typedI64.Add(3), typedI64.Swap(10), typedI64.CompareAndSwap(9, 12), typedI64.Load())
	var typedU32 atom.Uint32
	typedU32.Store(5)
	fmt.Println("typed uint32", typedU32.Load(), typedU32.Add(3), typedU32.Swap(11), typedU32.CompareAndSwap(10, 13), typedU32.Load())
	var typedU64 atom.Uint64
	typedU64.Store(6)
	fmt.Println("typed uint64", typedU64.Load(), typedU64.Add(3), typedU64.Swap(12), typedU64.CompareAndSwap(11, 14), typedU64.Load())
	var typedUptr atom.Uintptr
	typedUptr.Store(7)
	fmt.Println("typed uintptr", typedUptr.Load(), typedUptr.Add(3), typedUptr.Swap(13), typedUptr.CompareAndSwap(12, 15), typedUptr.Load())

	var flag atom.Bool
	flag.Store(true)
	fmt.Println("bool", flag.Load(), flag.Swap(false), flag.CompareAndSwap(false, true), flag.Load())
	var box atom.Value
	box.Store("x")
	fmt.Println("value", box.Load())

	var p atom.Pointer[int]
	p.Store(&value)
	first := p.Load()
	other := 8
	fmt.Println("pointer type", *first)
	previous := p.Swap(&other)
	fmt.Println("pointer swap", *previous, *p.Load())
	fmt.Println("pointer cas", p.CompareAndSwap(&other, &value), *p.Load(), p.CompareAndSwap(nil, &other), *p.Load())
}`)
}
