package main

import (
	"crypto/sha256"
	"fmt"
)

func SumOfOnesInByte(value byte) uint8 {
	buffer := int16(value)
	var ones uint8 = 0
	for i := 0; i < 8; i++ {
		if buffer%2 != 0 {
			ones++
		}
		buffer = buffer >> 1
	}
	return ones
}

func main() {
	a := "x"
	b := "X"

	d1, d2 := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	fmt.Printf("%x\n%x\n", d1, d2)
	totalDiff := 0
	for idx, _ := range d1 {
		diff := d1[idx] ^ d2[idx]
		totalDiff += int(SumOfOnesInByte(diff))
	}
	fmt.Println("Diff is: ", totalDiff)

