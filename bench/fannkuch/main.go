package main

import "fmt"

func fannkuch(n int) int {
	perm := make([]int, n)
	perm1 := make([]int, n)
	count := make([]int, n)
	for i := 0; i < n; i++ {
		perm1[i] = i
	}
	maxFlips := 0
	checksum := 0
	r := n
	for {
		for r > 0 {
			for i := 0; i < r; i++ {
				perm[i] = perm1[i]
			}
			flips := 0
			for perm[0] != 0 {
				k := perm[0]
				for i := 0; i < (k+1)/2; i++ {
					tmp := perm[i]
					perm[i] = perm[k-i]
					perm[k-i] = tmp
				}
				flips++
			}
			checksum += flips
			if flips > maxFlips {
				maxFlips = flips
			}
			for {
				if r == n {
					return maxFlips
				}
				perm1[0], perm1[r] = perm1[r], perm1[0]
				count[r]++
				if count[r] < r+1 {
					break
				}
				count[r] = 0
				r++
			}
			r--
		}
	}
}

func main() {
	fmt.Println(fannkuch(9))
}
