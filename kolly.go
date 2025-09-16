package main

import "fmt"

//Calculate adds and subtract two integers

func Calculate(a, b float64) (sum, difference float64) {
	sum = a + b
	difference = a - b
	return
}
func main() {
	fmt.Println(Calculate(10, 5))
	fmt.Println(Calculate(15, 6))
	fmt.Println(Calculate(1.4, 2))
}
