package main

import (
	"fmt"
	"time"
)

func cook(dish string) {
	for i := 1; i <= 3; i++ {
		fmt.Println("cooking", dish, "step", i)
		time.Sleep(time.Second)
	}
}

func main() {
	go cook("rice")
	go cook("soup")
	cook("meat")

}
