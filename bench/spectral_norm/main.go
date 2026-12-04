package main

import (
	"fmt"
	"math"
)

func evalA(i, j int) float64 {
	return 1.0 / float64((i+j)*(i+j+1)/2+i+1)
}

func multiplyAv(n int, v, out []float64) {
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += evalA(i, j) * v[j]
		}
		out[i] = sum
	}
}

func multiplyAtv(n int, v, out []float64) {
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += evalA(j, i) * v[j]
		}
		out[i] = sum
	}
}

func multiplyAtAv(n int, v, tmp, out []float64) {
	multiplyAv(n, v, tmp)
	multiplyAtv(n, tmp, out)
}

func main() {
	n := 550
	u := make([]float64, n)
	v := make([]float64, n)
	tmp := make([]float64, n)

	for i := 0; i < n; i++ {
		u[i] = 1
	}
	for i := 0; i < 10; i++ {
		multiplyAtAv(n, u, tmp, v)
		multiplyAtAv(n, v, tmp, u)
	}

	var vBv, vv float64
	for i := 0; i < n; i++ {
		vBv += u[i] * v[i]
		vv += v[i] * v[i]
	}
	fmt.Printf("%.9f\n", math.Sqrt(vBv/vv))
}
