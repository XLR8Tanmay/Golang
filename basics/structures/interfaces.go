package structures

import "fmt"

// Shape Interface which has methods Area() and Perimeter()
type Shape interface {
	Area() float64
	Perimeter() int
}

func PrintShapeArea(s Shape) float64 {
	return s.Area()
}

func PrintShapePerimeter(s Shape) int {
	return s.Perimeter()
}

// Rectangle Area and Perimeter Implementation
type Rectangle struct {
	length  int
	breadth int
}

func (r Rectangle) Area() float64 {
	return (float64)(r.length * r.breadth)
}

func (r Rectangle) Perimeter() int {
	return 2 * r.length * r.breadth
}

// Square Area and Perimeter Implementation
type Square struct {
	side int
}

func (s Square) Area() float64 {
	return (float64)(s.side * s.side)
}

func (s Square) Perimeter() int {
	return 4 * s.side
}

func ShapeInterfaceImplementation() {
	rect := Rectangle{
		length:  5,
		breadth: 6,
	}
	sq := Square{
		side: 4,
	}
	fmt.Println("Rectangle:", "Perimeter -", PrintShapePerimeter(rect), "Area -", PrintShapeArea(rect))
	fmt.Println("Square:", "Perimeter -", PrintShapePerimeter(sq), "Area -", PrintShapeArea(sq))
}
