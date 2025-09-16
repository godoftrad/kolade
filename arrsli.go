package main

import "fmt"

func main() {

	a := []int{}
	fmt.Println(a)
	fmt.Println("length: ", len(a))
	fmt.Println("capacity: ", cap(a))
	a = append(a, 1, 2, 3, 4, 5)
	fmt.Println(a)
	fmt.Println("length: ", len(a))
	fmt.Println("capacity: ", cap(a))

	statePopulation := map[string]int{
		"Nigeria": 12345,
		"kenya":   2456,
		"ghana":   34574,
	}
	fmt.Println(statePopulation)
	fmt.Println(statePopulation["ghana"])
	statePopulation["Abia"] = 42435353
	fmt.Println(statePopulation)
}
