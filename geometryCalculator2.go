package main

import (
	"fmt"
	"math"
)

// --- Interfaces ---
// Shape2D defines behavior for 2D shapes (area + perimeter)
type Shape2D interface {
	Area() float64
	Perimeter() float64
}

// Shape3D defines behavior for 3D shapes (surface area + volume)
type Shape3D interface {
	SurfaceArea() float64
	Volume() float64
}

// ====================================================================
//                           2D SHAPES
// ====================================================================

// --- Circle ---
type Circle struct {
	Radius float64
}

// Area of a circle = πr²
func (c Circle) Area() float64 {
	fmt.Println("----------------------------")
	return math.Pi * c.Radius * c.Radius
}

// Perimeter (Circumference) of a circle = 2πr
func (c Circle) Perimeter() float64 {
	fmt.Println("----------------------------")
	return 2 * math.Pi * c.Radius
}

// --- Rectangle ---
type Rectangle struct {
	Length, Width float64
}

// Area = length × width
func (r Rectangle) Area() float64 {
	fmt.Println("----------------------------")
	return r.Length * r.Width
}

// Perimeter = 2 × (length + width)
func (r Rectangle) Perimeter() float64 {
	fmt.Println("----------------------------")
	return 2 * (r.Length + r.Width)
}

// --- Triangle ---
type Triangle struct {
	Base, Height, SideA, SideB, SideC float64
}

// Area (using base × height) = ½ × base × height
// ⚠️ Simpler formula; you could also use Heron's formula for more accuracy
func (t Triangle) Area() float64 {
	fmt.Println("----------------------------")
	return 0.5 * t.Base * t.Height
}

// Perimeter = sum of 3 sides
func (t Triangle) Perimeter() float64 {
	fmt.Println("----------------------------")
	return t.SideA + t.SideB + t.SideC
}

// --- Square ---
type Square struct {
	Side float64
}

// Area = side²
func (s Square) Area() float64 {
	fmt.Println("----------------------------")
	return s.Side * s.Side
}

// Perimeter = 4 × side
func (s Square) Perimeter() float64 {
	fmt.Println("----------------------------")
	return 4 * s.Side
}

// ====================================================================
//                           3D SHAPES
// ====================================================================

// --- Cube ---
type Cube struct {
	Side float64
}

// Surface Area = 6 × side²
func (c Cube) SurfaceArea() float64 {
	fmt.Println("----------------------------")
	return 6 * c.Side * c.Side
}

// Volume = side³
func (c Cube) Volume() float64 {
	fmt.Println("----------------------------")
	return c.Side * c.Side * c.Side
}

// --- Cylinder ---
type Cylinder struct {
	Radius, Height float64
}

// Surface Area = 2πrh + 2πr²
func (c Cylinder) SurfaceArea() float64 {
	fmt.Println("----------------------------")
	return 2*math.Pi*c.Radius*c.Height + 2*math.Pi*c.Radius*c.Radius
}

// Volume = πr²h
func (c Cylinder) Volume() float64 {
	fmt.Println("----------------------------")
	return math.Pi * c.Radius * c.Radius * c.Height
}

// --- Sphere ---
type Sphere struct {
	Radius float64
}

// Surface Area = 4πr²
func (s Sphere) SurfaceArea() float64 {
	fmt.Println("----------------------------")
	return 4 * math.Pi * s.Radius * s.Radius
}

// Volume = (4/3)πr³
func (s Sphere) Volume() float64 {
	fmt.Println("----------------------------")
	return (4.0 / 3.0) * math.Pi * s.Radius * s.Radius * s.Radius
}

// --- Cone ---
type Cone struct {
	Radius, Height float64
}

// Surface Area = πr(r + l)
// where l = slant height = √(r² + h²)
func (c Cone) SurfaceArea() float64 {
	fmt.Println("----------------------------")
	l := math.Sqrt(c.Radius*c.Radius + c.Height*c.Height) // slant height
	return math.Pi * c.Radius * (c.Radius + l)
}

// Volume = (1/3)πr²h
func (c Cone) Volume() float64 {
	fmt.Println("----------------------------")
	return (1.0 / 3.0) * math.Pi * c.Radius * c.Radius * c.Height
}

// ====================================================================
//
//	MAIN PROGRAM
//
// ====================================================================
func main() {
	for {
		// Menu Display
		fmt.Println("-----------------------------------------------------------------------------")
		fmt.Println("=== Welcome to Kolade's Geometry Calculator (2D & 3D Shapes with Interfaces) ===")
		fmt.Println("Choose a shape:")
		fmt.Println("1. Circle")
		fmt.Println("2. Rectangle")
		fmt.Println("3. Triangle")
		fmt.Println("4. Square")
		fmt.Println("5. Cube")
		fmt.Println("6. Cylinder")
		fmt.Println("7. Sphere")
		fmt.Println("8. Cone")
		fmt.Println("9. Exit")

		// Get user choice
		var choice int
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)
		fmt.Println("\n----------------------------")

		// Switch menu
		switch choice {
		case 1:
			// Circle
			var r float64
			fmt.Print("Enter radius: ")
			fmt.Scan(&r)
			var s Shape2D = Circle{Radius: r}
			fmt.Println("Area:", s.Area())
			fmt.Println("Perimeter:", s.Perimeter())

		case 2:
			// Rectangle
			var l, w float64
			fmt.Print("Enter length and width: ")
			fmt.Scan(&l, &w)
			var s Shape2D = Rectangle{Length: l, Width: w}
			fmt.Println("Area:", s.Area())
			fmt.Println("Perimeter:", s.Perimeter())

		case 3:
			// Triangle
			var b, h, a, c, d float64
			fmt.Print("Enter base, height, and side a, side b, side c: ")
			fmt.Scan(&b, &h, &a, &c, &d)
			var s Shape2D = Triangle{Base: b, Height: h, SideA: a, SideB: c, SideC: d}
			fmt.Println("Area:", s.Area())
			fmt.Println("Perimeter:", s.Perimeter())

		case 4:
			// Square
			var side float64
			fmt.Print("Enter side: ")
			fmt.Scan(&side)
			var s Shape2D = Square{Side: side}
			fmt.Println("Area:", s.Area())
			fmt.Println("Perimeter:", s.Perimeter())

		case 5:
			// Cube
			var side float64
			fmt.Print("Enter side: ")
			fmt.Scan(&side)
			var s Shape3D = Cube{Side: side}
			fmt.Println("Surface Area:", s.SurfaceArea())
			fmt.Println("Volume:", s.Volume())

		case 6:
			// Cylinder
			var r, h float64
			fmt.Print("Enter radius and height: ")
			fmt.Scan(&r, &h)
			var s Shape3D = Cylinder{Radius: r, Height: h}
			fmt.Println("Surface Area:", s.SurfaceArea())
			fmt.Println("Volume:", s.Volume())

		case 7:
			// Sphere
			var r float64
			fmt.Print("Enter radius: ")
			fmt.Scan(&r)
			var s Shape3D = Sphere{Radius: r}
			fmt.Println("Surface Area:", s.SurfaceArea())
			fmt.Println("Volume:", s.Volume())

		case 8:
			// Cone
			var r, h float64
			fmt.Print("Enter radius and height: ")
			fmt.Scan(&r, &h)
			var s Shape3D = Cone{Radius: r, Height: h}
			fmt.Println("Surface Area:", s.SurfaceArea())
			fmt.Println("Volume:", s.Volume())

		case 9:
			// Exit program
			fmt.Println("Exiting, goodbye!")
			return

		default:
			// Handle invalid input
			fmt.Println("Invalid choice")
		}
	}
}
