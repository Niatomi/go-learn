package main

import "fmt"

func main() {
	a := []string{"1", "2"}
	fmt.Println(&a[0])
	fmt.Println(&a[1])
	var afterMathFuncs []func()

	//for _, val := range a {
	//	afterMathFuncs = append(afterMathFuncs, func() {
	//		fmt.Println(val)
	//	})
	//}
	for i := 0; i < len(a); i++ {
		afterMathFuncs = append(afterMathFuncs, func() {
			fmt.Println(a[i])
		})
	}
	for _, f := range afterMathFuncs {
		f()
	}
}
