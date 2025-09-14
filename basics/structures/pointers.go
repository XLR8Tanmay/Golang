package structures

import "fmt"

// When reference is passed
func callByReference(x *string) {
	fmt.Println("Before callByReference element is:", x)
	*x = "Hello changed !!"
	fmt.Println("After callByReference function element is:", x)
}

// When value is passed
func callByValue(x string) {
	fmt.Println("Before callByValue element is:", x)
	x = "World changed !!"
	fmt.Println("After callByValue function element is:", x)
}

func PointerDemo() {
	x := 7

	// & always gives the memory address of the pointer
	y := &x
	fmt.Println(x, y)

	// * gives the value present at a memory location
	*y = 8
	fmt.Println(x, y)

	s := "Hello"
	callByReference(&s)

	t := "World"
	callByValue(t)

}
