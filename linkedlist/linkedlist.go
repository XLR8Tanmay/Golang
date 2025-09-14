package linkedlist

import "fmt"

type LinkedListNode struct {
	data int
	next *LinkedListNode
}

type LinkedList struct {
	head *LinkedListNode
}

func (list *LinkedList) AddNode(data int) {
	newNode := &LinkedListNode{
		data: data,
		next: nil,
	}
	if list.head == nil {
		list.head = newNode
		return
	}

	current := list.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
}

func (list *LinkedList) DeleteLastNode() {
	if list.head == nil {
		fmt.Println("Linkedlist is empty")
		return
	}
	if list.head.next == nil {
		list.head = nil
		fmt.Println("Deleted head node")
		return
	}
	current := list.head
	for current.next.next != nil {
		current = current.next
	}
	current.next = nil
}

func (list *LinkedList) DeleteNodeAtPosition(pos int) {
	if list.head == nil {
		fmt.Println("Linkedlist is empty")
		return
	}
	var counter int = 0
	currentNode := list.head
	for counter != pos-1 {
		if currentNode.next == nil {
			fmt.Println("Position out of range")
			return
		}
		currentNode = currentNode.next
		counter++
	}
	if currentNode.next.next == nil {
		currentNode.next = nil
		fmt.Println("Deleted last node")
		return
	}
	currentNode.next = currentNode.next.next
}

func (list *LinkedList) CountNodes() int {
	current := list.head
	counter := 0
	if current == nil {
		fmt.Println("Linkedlist is empty")
		return 0
	}
	for current != nil {
		counter++
		current = current.next
	}
	return counter
}

func (list *LinkedList) Display() {
	current := list.head
	if current == nil {
		fmt.Println("Linked List is empty")
		return
	}
	for current != nil {
		fmt.Printf("%v -> ", current.data)
		current = current.next
	}
	fmt.Printf("nil")
	fmt.Println()
}
