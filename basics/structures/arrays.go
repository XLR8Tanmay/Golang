package structures

import "fmt"

func ArrayDeclarations() {

	// Declaration of array of fixed length (Values to be assigned later)
	var defaultArr [3]int
	fmt.Println("Declaration of fixed length array with values to be assigned later:", defaultArr)

	//  Array declaration with initialization
	var initializedArr = []int{1, 2, 3}
	fmt.Println("Declaration of array with initialization:", initializedArr)

	// Array declaration using make
	var makeArr = make([]int, 3)
	for i := range len(makeArr) {
		makeArr[i] = i
	}
	fmt.Println("Array using make:", makeArr)

	// Array declaration using new (This creates a pointer to the array with empty values)
	var newArr = new([3]int)
	fmt.Println("Pointer to array using new keyword is:", newArr)
	fmt.Println("Values inside array created with new keyword are:", *newArr)

	// Short-hand declaration of an array
	shortArr := []int{1, 2, 3}
	fmt.Println("Short hand declaration of array is:", shortArr)
}

func ReadArrayElementsFromStdin() {
	var n int
	fmt.Println("Enter the size of the array")
	fmt.Scan(&n)

	var arr = make([]int, n)
	fmt.Println("Enter the elements in the array:")
	for i := range len(arr) {
		fmt.Scan(&arr[i])
	}
	fmt.Println("Array is:", arr)
}
