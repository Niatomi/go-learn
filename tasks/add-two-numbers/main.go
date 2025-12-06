package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	if l1 == nil && l2 == nil {
		return nil
	}
	a, b := 0, 0
	if l1 != nil {
		a = l1.Val
	}
	if l2 != nil {
		b = l2.Val
	}
	result := a + b
	add, est := result/10, result%10
	fmt.Println(l1, l2, add, est)
	var next1, next2 *ListNode
	if l1 != nil {
		next1 = l1.Next
		if l1.Next != nil {
			l1.Next.Val += add
			add = 0
		}
	}
	if l2 != nil {
		next2 = l2.Next
		if l2.Next != nil {
			l2.Next.Val += add
		}
	}
	return &ListNode{
		Val:  est,
		Next: addTwoNumbers(next1, next2),
	}
}

func main() {
	a := ListNode{
		Val: 2,
		Next: &ListNode{
			Val: 4,
			Next: &ListNode{
				Val:  3,
				Next: nil,
			},
		},
	}
	b := ListNode{
		Val: 5,
		Next: &ListNode{
			Val: 6,
			Next: &ListNode{
				Val:  4,
				Next: nil,
			},
		},
	}
	res := addTwoNumbers(&a, &b)
	cur := res
	sep := ""
	fmt.Print("[")
	for {
		if cur == nil {
			break
		}
		fmt.Print(sep + fmt.Sprintf("%d", cur.Val))
		cur = cur.Next
		sep = ", "
	}
	fmt.Print("]\n")
}
