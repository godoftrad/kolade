package main

import "fmt"

func main() {
	var identityMatrix [3][3]int = [3][3]int{[3]int{1, 0, 0},
		[3]int{0, 1, 0},
		[3]int{0, 0, 1}}
	fmt.Println(identityMatrix)

	a := []int{1, 2, 3, 4, 5}
	b := a[1:]
	c := a[:len(a)-1]
	d := append(a[:2], a[3:]...)
	fmt.Println(b)
	fmt.Println(c)
	fmt.Printf("d: %d", d)
}
