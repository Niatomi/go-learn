package dls

import (
	"bytes"
	"fmt"
)

type item[T comparable] struct {
	value T
	prev  *item[T]
	next  *item[T]
}

type DLS[T comparable] struct {
	items *item[T]
	Len   int
}

func NewDLS[T comparable]() DLS[T] {
	return DLS[T]{
		items: nil,
		Len:   0,
	}
}

func (d *DLS[T]) Append(value T) {
	d.Len++
	if d.items == nil {
		d.items = &item[T]{
			value: value,
			prev:  nil,
			next:  nil,
		}
		return
	}
	curItem := d.items
	for {
		if curItem.next != nil {
			curItem = curItem.next
			continue
		}
		curItem.next = &item[T]{
			value: value,
			prev:  curItem,
			next:  nil,
		}
		break
	}
}

func (d *DLS[T]) String() string {
	buf := bytes.NewBuffer([]byte{})
	sep := ""
	curItem := d.items
	buf.Write([]byte("["))
	for {
		if curItem == nil {
			break
		}
		str := fmt.Sprintf("%v%v", sep, curItem.value)
		buf.Write([]byte(str))
		sep = " "
		curItem = curItem.next
	}
	buf.Write([]byte("]"))
	return buf.String()
}

func (d *DLS[T]) All() []T {
	res := make([]T, 0, d.Len)
	curItem := d.items
	for {
		if curItem == nil {
			break
		}
		res = append(res, curItem.value)
		curItem = curItem.next
	}
	return res
}

func (d *DLS[T]) RemoveAt(idx int) (T, bool) {
	var res T

	if idx >= d.Len {
		return res, false
	}
	curItem := d.items
	for i := 0; i != idx; i++ {
		curItem = curItem.next
	}
	if curItem.next != nil {
		curItem.next.prev = curItem.prev
	}
	if curItem.prev != nil {
		curItem.prev.next = curItem.next
	}
	res = curItem.value

	return res, true
}

func (d *DLS[T]) Remove(value T) (T, bool) {
	var res T
	for idx, arg := range d.All() {
		if arg != value {
			continue
		}
		return d.RemoveAt(idx)
	}

	return res, true
}

func (d *DLS[T]) First() *T {
	if d.Len == 0 {
		return nil
	}
	val := d.items.value
	return &val
}
func (d *DLS[T]) Last() *T {
	if d.Len == 0 {
		return nil
	}
	var res *T
	for _, arg := range d.All() {
		res = &arg
	}
	return res
}
