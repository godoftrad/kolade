package main

import "fmt"

type car struct {
	brand  string
	colour string
	size   float64
	others string
	weight float64
}

func main() {
	var c1 = car{"toyota", "red", 64, "lexus", 150.66}

	fmt.Printf("%v\n", c1)
	c2 := car{"lexus", "green", 22, "ex", 123}
	fmt.Printf("%v\n", c2)
}
