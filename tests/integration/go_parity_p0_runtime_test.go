package integration_test

import "testing"

func TestClearComplexSliceUsesComplexZero(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	values := []complex128{complex(1, 2), complex(3, 4)}
	clear(values)
	fmt.Printf("%v|%v\n", values[0], values[1])
	fmt.Println(real(values[0]) == 0, imag(values[0]) == 0, real(values[1]) == 0, imag(values[1]) == 0)

	small := []complex64{complex(5, 6), complex(7, 8)}
	clear(small)
	fmt.Printf("%v|%v\n", small[0], small[1])
	fmt.Println(real(small[0]) == 0, imag(small[0]) == 0, real(small[1]) == 0, imag(small[1]) == 0)
}
`)
}

func TestSlicesMinMaxKeepSignedZeroOrder(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
	"slices"
)

func main() {
	positive := 0.0
	negative := math.Copysign(0, -1)

	fmt.Println(math.Signbit(slices.Min([]float64{positive, negative})))
	fmt.Println(math.Signbit(slices.Max([]float64{negative, positive})))
	fmt.Println(math.Signbit(slices.Min([]float64{negative, positive})))
	fmt.Println(math.Signbit(slices.Max([]float64{positive, negative})))
	fmt.Println(math.IsNaN(slices.Min([]float64{math.NaN(), positive})))
	fmt.Println(math.IsNaN(slices.Max([]float64{positive, math.NaN()})))
}
`)
}

func TestSyncPoolKeepsTypedNilInterface(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
)

func main() {
	pool := sync.Pool{}

	var nilSlice []int
	pool.Put(nilSlice)
	got := pool.Get()
	fmt.Printf("%T|%t\n", got, got == nil)

	var nilMap map[string]int
	pool.Put(nilMap)
	got = pool.Get()
	fmt.Printf("%T|%t\n", got, got == nil)

	pool.Put(nil)
	fmt.Printf("%t\n", pool.Get() == nil)
}
`)
}

func TestReadAtReportsEOFOnShortRead(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "go2js-readat-short-read.txt")
	if err := os.WriteFile(path, []byte("abc"), 0644); err != nil {
		panic(err)
	}

	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	defer os.Remove(path)

	short := make([]byte, 8)
	read, err := file.ReadAt(short, 0)
	fmt.Println(read, err == io.EOF, string(short[:read]))

	exact := make([]byte, 3)
	read, err = file.ReadAt(exact, 0)
	fmt.Println(read, err == nil, string(exact[:read]))
}
`)
}

func TestTimeZeroAndYearsBelowOneHundred(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"time"
)

func main() {
	epoch := time.Unix(0, 0).UTC()
	zeroWithNanos := time.Date(1, time.January, 1, 0, 0, 0, 1, time.UTC)
	fmt.Println(time.Time{}.IsZero(), epoch.IsZero(), time.Time{}.Add(0).IsZero(), zeroWithNanos.IsZero())

	small := time.Date(50, time.January, 2, 3, 4, 5, 0, time.UTC)
	fmt.Println(small.Format("2006-01-02T15:04:05Z07:00"))
	fmt.Println(time.Date(1, time.January, 2, 0, 0, 0, 0, time.UTC).YearDay())
	fmt.Println(time.Date(99, time.December, 31, 23, 59, 59, 0, time.UTC).Format("2006-01-02 15:04:05"))
}
`)
}

func TestFmtBadVerbThroughBoxedInterfaceAndWideInteger(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Number int

func main() {
	value := Number(65)
	var boxed any = value
	fmt.Printf("%s|%f|%d\n", boxed, boxed, boxed)

	wide := uint64(1<<62 + 7)
	fmt.Printf("%s|%f|%d\n", wide, wide, wide)
}
`)
}
