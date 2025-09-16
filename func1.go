package main

import "fmt"

type Animal struct {
	name   string
	origin string
}

type Bird struct {
	Animal
	canFly   bool
	speedKPH float64
}

func main() {
	b := Bird{}
	b.name = "tin"
	b.origin = "Nigeria"
	b.canFly = true
	b.speedKPH = 52

	fmt.Println(b)
	/*	var num float64 = 65
		fmt.Println("Hi Kolade")
		var result = math.Sqrt(num)
		fmt.Printf("the output is %.2f thank you", result) */

}
