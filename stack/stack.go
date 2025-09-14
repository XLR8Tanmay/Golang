package stack

import "fmt"

type Stack struct {
	items []int
}

func (stack *Stack) Push(element int) {
	stack.items = append(stack.items, element)
}

func (stack *Stack) IsEmpty() bool {
	return len(stack.items) == 0
}

func (stack *Stack) Peek() (*int, bool) {
	if stack.IsEmpty() {
		return nil, false
	}
	return &stack.items[len(stack.items)-1], true
}

func (stack *Stack) Pop() (*int, bool) {
	if stack.IsEmpty() {
		return nil, false
	}
	last_item := &stack.items[len(stack.items)-1]
	stack.items = stack.items[:len(stack.items)-1]
	return last_item, true
}

func (stack *Stack) Size() int {
	return len(stack.items)
}

func (stack *Stack) Display() {
	fmt.Print("[")
	for ele := range len(stack.items) {
		fmt.Print(ele)
		fmt.Print(" ")
	}
	fmt.Print("]")
	fmt.Println()
}
