package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// workerChannel calculates the sum from start to end and sends the result to the channel
func workerChannel(start, end int, results chan int) {
	sum := 0
	for i := start; i <= end; i++ { // loop through the assigned range
		sum += i // accumulate sum
	}
	results <- sum // send the partial sum to the results channel
}

func main() {
	// Create a reader to get user input from the terminal
	reader := bufio.NewReader(os.Stdin)

	// --- Read N ---
	fmt.Print("Enter the value of N: ")
	nInput, err := reader.ReadString('\n') // read the line
	if err != nil {                        // handle read errors
		fmt.Println("read error:", err)
		return
	}
	nInput = strings.TrimSpace(nInput) // remove spaces, \n, \r
	N, err := strconv.Atoi(nInput)     // convert string to int
	if err != nil {                    // handle conversion errors
		fmt.Println("invalid N:", err)
		return
	}

	// --- Read number of goroutines ---
	fmt.Print("Enter number of goroutines: ")
	gInput, err := reader.ReadString('\n') // read the line
	if err != nil {
		fmt.Println("read error:", err)
		return
	}
	gInput = strings.TrimSpace(gInput)
	numGoroutines, err := strconv.Atoi(gInput) // convert string to int
	if err != nil || numGoroutines <= 0 {      // check for invalid input
		fmt.Println("invalid goroutine count")
		return
	}

	// Divide the work among goroutines
	chunkSize := N / numGoroutines
	results := make(chan int, numGoroutines) // buffered channel to store results

	startTime := time.Now() // record start time

	// --- Launch goroutines ---
	for i := 0; i < numGoroutines; i++ {
		start := i*chunkSize + 1   // calculate start of this chunk
		end := (i + 1) * chunkSize // calculate end of this chunk
		if i == numGoroutines-1 {  // last goroutine may need to go up to N
			end = N // ensure last chunk covers remainder
		}
		go workerChannel(start, end, results) // launch goroutine for this chunk
	}

	// --- Collect results ---
	total := 0
	for i := 0; i < numGoroutines; i++ { // read partial sums from channel
		total += <-results
	}

	// --- Print results ---
	fmt.Println("Final Total:", total)
	elapsed := time.Since(startTime) // calculate total execution time
	fmt.Println()
	fmt.Println("Execution Time:", elapsed)
}
