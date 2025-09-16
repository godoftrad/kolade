package main

import "fmt"

var num = 5

func main() {
	num := 4
	if num < 5 {
		fmt.Println("Hey", num)
	} else {
		fmt.Println("bye", num)
	}
}
