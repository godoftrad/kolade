package main

import (
	"fmt"
	"math"
)

// circleCalc handles circle calculations (area or circumference).
func circleCalc() {
	var r float64 // r stores the radius entered by the user

	fmt.Println()
	fmt.Println("Enter your radius: ")
	fmt.Scanln(&r)

	// Display menu for circle calculations
	fmt.Println("1. Area")
	fmt.Println("2. Circumference")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	// Perform calculation based on user choice
	if option == 1 {
		area := math.Pi * r * r
		fmt.Printf("\nArea of a circle = %.2f\n", area)
		fmt.Println("----------------------------")
	} else if option == 2 {
		circ := 2 * math.Pi * r
		fmt.Printf("\nCircumference of a circle = %.2f\n", circ)
		fmt.Println("----------------------------")
	} else {
		fmt.Println("\nInvalid option")
		fmt.Println("----------------------------")
	}
}

// rectCalc handles rectangle calculations (area or perimeter).
func rectCalc() {
	var l, w float64 // l = length, w = width

	fmt.Println()
	fmt.Println("Enter Length: ")
	fmt.Scanln(&l)
	fmt.Println("Enter Width: ")
	fmt.Scanln(&w)

	// Display menu for rectangle calculations
	fmt.Println("1. Area")
	fmt.Println("2. Perimeter")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		area := l * w
		fmt.Printf("\nArea of a rectangle = %.2f\n", area)
		fmt.Println("----------------------------")
	} else if option == 2 {
		peri := 2 * (l + w)
		fmt.Printf("\nPerimeter of a rectangle = %.2f\n", peri)
		fmt.Println("----------------------------")
	}
}

// triangleCalc handles triangle calculations (area or perimeter).
func triangleCalc() {
	var a, b, c float64      // sides of the triangle
	var base, height float64 // base and height for area calculation

	fmt.Println()
	fmt.Println("Enter a")
	fmt.Scanln(&a)
	fmt.Println("Enter b")
	fmt.Scanln(&b)
	fmt.Println("Enter c")
	fmt.Scanln(&c)
	fmt.Println("Enter base")
	fmt.Scanln(&base)
	fmt.Println("Enter height")
	fmt.Scanln(&height)

	// Display menu for triangle calculations
	fmt.Println("1. Area")
	fmt.Println("2. Perimeter")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		area := 0.5 * base * height
		fmt.Printf("\nArea of a Triangle = %.2f\n", area)
		fmt.Println("----------------------------")
	} else if option == 2 {
		peri := a + b + c
		fmt.Printf("\nPerimeter of a Triangle = %.2f\n", peri)
		fmt.Println("----------------------------")
	}
}

// squareCalc handles square calculations (area or perimeter).
func squareCalc() {
	var a float64 // a = side length

	fmt.Println()
	fmt.Println("Enter a: ")
	fmt.Scanln(&a)

	// Display menu for square calculations
	fmt.Println("1. Area")
	fmt.Println("2. Perimeter")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		area := a * a
		fmt.Printf("\nArea of a Square = %.2f\n", area)
		fmt.Println("----------------------------")
	} else if option == 2 {
		peri := 4 * a
		fmt.Printf("\nPerimeter of a Square = %.2f\n", peri)
		fmt.Println("----------------------------")
	}
}

// cubeCalc handles cube calculations (surface area or volume).
func cubeCalc() {
	var a float64 // a = side length

	fmt.Println()
	fmt.Println("Enter a: ")
	fmt.Scanln(&a)

	// Display menu for cube calculations
	fmt.Println("1. Surface Area")
	fmt.Println("2. Volume")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		surArea := 6 * a * a
		fmt.Printf("\nSurface Area of a Cube = %.2f\n", surArea)
		fmt.Println("----------------------------")
	} else if option == 2 {
		V := a * a * a
		fmt.Printf("\nVolume of a Cube = %.2f\n", V)
		fmt.Println("----------------------------")
	}
}

// cylCalc handles cylinder calculations (surface area or volume).
func cylCalc() {
	var r, h float64 // r = radius, h = height

	fmt.Println()
	fmt.Println("Enter radius: ")
	fmt.Scanln(&r)
	fmt.Println("Enter height")
	fmt.Scanln(&h)

	// Display menu for cylinder calculations
	fmt.Println("1. Surface Area")
	fmt.Println("2. Volume")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		surArea := (2 * math.Pi * r * r) + (2 * math.Pi * r * h)
		fmt.Printf("\nSurface area of a Cylinder = %.2f\n", surArea)
		fmt.Println("----------------------------")
	} else if option == 2 {
		V := math.Pi * r * r * h
		fmt.Printf("\nVolume of a Cylinder = %.2f\n", V)
		fmt.Println("----------------------------")
	}
}

// sphereCalc handles sphere calculations (surface area or volume).
func sphereCalc() {
	var r float64 // r = radius

	fmt.Println()
	fmt.Println("Enter radius: ")
	fmt.Scanln(&r)

	// Display menu for sphere calculations
	fmt.Println("1. Surface Area")
	fmt.Println("2. Volume")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		surArea := 4 * math.Pi * r * r
		fmt.Printf("\nSurface area of a Sphere = %.2f\n", surArea)
		fmt.Println("----------------------------")
	} else if option == 2 {
		V := (4.0 / 3.0) * math.Pi * r * r * r
		fmt.Printf("\nVolume of a Sphere = %.2f\n", V)
		fmt.Println("----------------------------")
	}
}

// coneCalc handles cone calculations (surface area or volume).
func coneCalc() {
	var r, h, l float64 // r = radius, h = height, l = slant height

	fmt.Println()
	fmt.Println("Enter radius: ")
	fmt.Scanln(&r)
	fmt.Println("Enter height")
	fmt.Scanln(&h)
	fmt.Println("Enter slant height: ")
	fmt.Scanln(&l)

	// Display menu for cone calculations
	fmt.Println("1. Surface Area")
	fmt.Println("2. Volume")
	fmt.Print("Choose an option: ")

	var option int
	fmt.Scanln(&option)

	if option == 1 {
		surArea := (math.Pi * r * r) + (math.Pi * r * l)
		fmt.Printf("\nSurface area of a Cone = %.2f\n", surArea)
		fmt.Println("----------------------------")
	} else if option == 2 {
		V := (math.Pi * r * r * h) / 3
		fmt.Printf("\nVolume of a Cone = %.2f\n", V)
		fmt.Println("----------------------------")
	}
}

// main is the program entry point that provides the menu and routes choices.
func main() {
	for {
		// Display main menu
		fmt.Println("\nWelcome to Kolade's Geometry calculator (2D & 3D Shapes)")
		fmt.Println("1. Circle")
		fmt.Println("2. Rectangle ")
		fmt.Println("3. Triangle")
		fmt.Println("4. Square")
		fmt.Println("5. Cube")
		fmt.Println("6. Cylinder")
		fmt.Println("7. Sphere")
		fmt.Println("8. Cone")
		fmt.Println("9. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scanln(&choice)

		// Run calculation based on choice
		switch choice {
		case 1:
			fmt.Println()
			circleCalc()
		case 2:
			fmt.Println()
			rectCalc()
		case 3:
			fmt.Println()
			triangleCalc()
		case 4:
			fmt.Println()
			squareCalc()
		case 5:
			fmt.Println()
			cubeCalc()
		case 6:
			fmt.Println()
			cylCalc()
		case 7:
			fmt.Println()
			sphereCalc()
		case 8:
			fmt.Println()
			coneCalc()
		case 9:
			fmt.Println("\nExit, Kolade says byeeeee!\n")
			return
		default:
			fmt.Println("\nInvalid choice\n")
		}
	}
}
