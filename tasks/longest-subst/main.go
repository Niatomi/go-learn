package main

import (
	"fmt"
)

func lengthOfLongestSubstring(s string) int {
	if len(s) == 0 {
		return 0
	}
	tmp := map[int]bool{}
	probRes := 0
	exitCheck := false
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		tmp = map[int]bool{}
		exitCheck = false
		for j := i; j < len(r); j++ {
			if tmp[j] {
				exitCheck = true
			}
			if exitCheck {
				break
			}
			tmp[j] = true
		}
		if len(tmp) > probRes {
			probRes = len(tmp)
		}
	}
	return probRes
}

func _lengthOfLongestSubstring(s string) int {
	ans := 0

	i := 0

	arr := make([]int, 256)

	for idx, val := range s {
		arr[val]++

		for arr[val] > 1 {
			arr[s[i]]--
			i++
		}

		if ans < idx-i+1 {
			ans = idx - i + 1
		}
	}
	return ans
}

func __lengthOfLongestSubstring(s string) int {
	if len(s) == 0 {
		return 0
	}
	characterMap := make(map[rune]int)

	var left, maxLen int

	for right, r := range s {
		if prev, seen := characterMap[r]; seen && prev+1 > left {
			left = prev + 1
		}
		characterMap[r] = right
		maxLen = max(maxLen, right-left+1)
	}

	return maxLen
}

func main() {
	cases := []string{"abcabcbb", "bbbbbb", "wke", "dvdf"}
	for _, arg := range cases {
		fmt.Println()
		res := lengthOfLongestSubstring(arg)
		fmt.Println(arg, res)
	}
}
