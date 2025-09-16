package main

import "fmt"

type person struct {
	name string
	age  int
}

func main() {
	//array of strings
	fruits := [...]string{"Apple", "Banana", "Mango"}
	fmt.Println("Fruits: ", fruits)

	//array of struct
	people := []person{
		{"Bob", 25},
		{"Alice", 30},
	}
	fmt.Println("People:", people)
}
