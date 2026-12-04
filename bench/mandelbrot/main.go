package main

import "fmt"

func main() {
	const w, h = 400, 400
	total := 0
	for y := 0; y < h; y++ {
		ci := 2.0*float64(y)/float64(h) - 1.0
		for x := 0; x < w; x++ {
			cr := 2.0*float64(x)/float64(w) - 1.5
			zr, zi := 0.0, 0.0
			i := 0
			for ; i < 50; i++ {
				zr2 := zr * zr
				zi2 := zi * zi
				if zr2+zi2 > 4.0 {
					break
				}
				zi = 2.0*zr*zi + ci
				zr = zr2 - zi2 + cr
			}
			total += i
		}
	}
	fmt.Println(total)
}
