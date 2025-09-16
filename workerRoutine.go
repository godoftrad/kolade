package main

import (
	"fmt"
	"sync"
	"time"
)

// simulateWorker represents a single worker task
func simulateWorker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // signals the WaitGroup that this worker is done when function ends

	fmt.Printf("Worker %d: working...\n", id)
	time.Sleep(10 * time.Second) // simulate a long-running task (5 seconds)
	fmt.Printf("Worker %d: done\n", id)
}

func main() {
	var wg sync.WaitGroup   // create a WaitGroup to track goroutines
	totalWorkers := 100     // total number of workers to launch
	startTime := time.Now() // record the start time to measure execution duration

	// Launch worker goroutines
	for i := 1; i < totalWorkers; i++ {
		wg.Add(1)                 // increment WaitGroup counter before launching goroutine
		go simulateWorker(i, &wg) // start the worker concurrently
	}

	wg.Wait() // block until all workers have called wg.Done()
	fmt.Println("all workers finished")

	elapsed := time.Since(startTime) // calculate total execution time
	fmt.Println()
	fmt.Println("Execution Time:", elapsed)
}
