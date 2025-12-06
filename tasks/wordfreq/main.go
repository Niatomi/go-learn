package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	totalWordsCount := 0
	wordsStats := make(map[string]float64)
	input := bufio.NewScanner(os.Stdin)
	input.Split(bufio.ScanWords)
	for {
		err := input.Scan()
		if !err {
			break
		}
		word := input.Text()
		wordsStats[word]++
		totalWordsCount++
	}
	for key, ammount := range wordsStats {
		mean := ammount / float64(totalWordsCount)
		wordsStats[key] = mean
		fmt.Printf("%s: %f\n", key, mean)
	}
}
