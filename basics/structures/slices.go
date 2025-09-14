package structures

import "fmt"

/*
1. A slice is a descriptor: pointer → underlying array, len, cap.
2. len(s) = number of accessible elements. cap(s) = size until reallocation needed.
3. Slices are views into arrays. Slicing (s[a:b]) does not copy: it shares the same array.
4. make([]T, len, cap) creates a slice backed by a new array. new([]T) is different (rarely used).
5. append may reuse the same underlying array if cap suffices; otherwise it allocates a new array and copies elements.
6. copy(dst, src) copies elements, returns number copied. Use to avoid aliasing.
7. A nil slice vs empty slice: var s []int → nil (len 0, cap 0), s := []int{} → empty non-nil (len 0, cap 0+).
8. Passing slice to function passes the slice header (pointer, len, cap) by value; modifying elements affects the same underlying array, but re-slicing with append which reallocates doesn’t change caller’s slice header.
*/

func Slices() {
	s := make([]int, 3, 5) // Declaring a slice of []int type with length 3 and capacity of 5
	fmt.Println("Slice:", s, "Length:", len(s), "Capacity:", cap(s))

	arr := []int{1, 2, 3, 4, 5}
	s = arr[1:4]
	fmt.Println("Slice after taking elements from arr is:", s, "Array is:", arr)
	s[0] = 9 // Changes arr[1] value also
	fmt.Println("Slice after changing value at index 0:", s, "Array is:", arr)

	// Appending element to a slice
	s = append(s, 6, 7)
	fmt.Println("Slice after appending elements is:", s)

	// Copy elements from slice
	dest := make([]int, 5)
	copy(dest, s)
	fmt.Println("Destination slice after copying from s is:", dest)

	// Delete element at particular position
	dest = append(dest[0:1], dest[2:]...)
	fmt.Println("Destination slice after removing element at index 1 is:", dest)

	// Insert elements in the slice at particular position
	dest = append(dest[0:1], append([]int{1, 2}, dest[1:]...)...)
	fmt.Println("Inserting arr elements at index 1:", dest)

}
