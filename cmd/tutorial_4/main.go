package main

import (
	"fmt"
)

func main() {
	// Fixed array
	var intArr [3]int32
	intArr[0] = 1
	fmt.Println("Fixed array", intArr[0])
	fmt.Println("Fixed array", intArr[:1])
	fmt.Println("Fixed array", intArr[1:3])
	fmt.Println((&intArr[0]))
	fmt.Println(&intArr[1])

	shortHand := [3]int32{1, 2, 3}
	fmt.Println(shortHand)
	compilerDecidedSizeArray := [...]int32{1, 2, 3}
	fmt.Println(compilerDecidedSizeArray)

	// Slices
	intSlice := []int32{1, 2, 3}
	fmt.Println("Sliced array b", intSlice)
	intSlice = append(intSlice, 4)
	fmt.Println("Sliced array a", intSlice)

	spreadSlice := append(intSlice, intSlice...)
	fmt.Println("Spreaded array", spreadSlice)

	// Map
	var valMap map[string]uint8 = make(map[string]uint8)
	valMap["a"] = 1
	valMap["b"] = 2
	fmt.Println("Map", valMap)
	fmt.Println("Map", valMap["a"])

	var initialMap map[string]uint8 = map[string]uint8{"Adam": 23, "Sarah": 45}
	fmt.Println(initialMap)

	var age, exists = initialMap["Jason"]
	fmt.Printf("Age %v for Jason exists: %v", age, exists)

	delete(initialMap, "Adam")
	fmt.Println(initialMap)

	for k, v := range valMap {
		println(k, "=", v)
	}
	println()
	for idx, v := range shortHand {
		println(idx, "=", v)
	}

	println("Loop to 10")
	for i := 0; i <= 10; i++ {
		println(i)
	}
}
