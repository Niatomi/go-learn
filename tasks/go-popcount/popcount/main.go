package popcount

// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 45.

// (Package doc comment intentionally malformed to demonstrate golint.)
// !+

import (
	"fmt"
	"sync"
)

// pc[i] is the population count of i.
var loadPcOnce sync.Once
var pc [256]byte

func initPc() {
	for i := range pc {
		pc[i] = pc[i/2] + byte(i&1)
	}
}

// PopCount returns the population count (number of set bits) of x.
func PopCount(x uint64) int {
	loadPcOnce.Do(initPc)
	return int(pc[byte(x>>(0*8))] +
		pc[byte(x>>(1*8))] +
		pc[byte(x>>(2*8))] +
		pc[byte(x>>(3*8))] +
		pc[byte(x>>(4*8))] +
		pc[byte(x>>(5*8))] +
		pc[byte(x>>(6*8))] +
		pc[byte(x>>(7*8))])
}

func main() {
	fmt.Println(pc)
	var newPc [256]int
	for idx, _ := range pc {
		newPc[idx] = PopCount(uint64(idx))
	}
	fmt.Println(byte(3 >> (7 * 8)))
}

//!-
