package main

import "fmt"

func main() {
	ch := make(chan int, 2)

	go func() {
		ch <- 10
		ch <- 20
		ch <- 30
		ch <- 40
		close(ch)
	}()

	for val := range ch {
		fmt.Println(val)
	}
}
