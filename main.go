package main

import (
	"dsa/stack"
)

func main() {
	/*
		// LinkedList Implementations.
		linkedList := linkedlist.LinkedList{}
		linkedList.AddNode(3)
		linkedList.AddNode(4)
		linkedList.AddNode(5)
		linkedList.AddNode(6)
		linkedList.AddNode(7)
		linkedList.Display()

		linkedList.DeleteLastNode()
		linkedList.Display()

		linkedList.DeleteNodeAtPosition(2)
		linkedList.Display()

		linkedList.DeleteNodeAtPosition(5)
		linkedList.Display()

		linkedList.DeleteNodeAtPosition(2)
		linkedList.Display()

		linkedList.DeleteNodeAtPosition(0)
		linkedList.Display()

	*/
	st := stack.Stack{}
	st.Push(3)
	st.Push(4)
	st.Push(5)
	st.Push(6)
	st.Display()
	st.IsEmpty()
	st.Peek()
	st.Pop()
	st.Display()
}
