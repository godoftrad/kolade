package main

import (
	"fmt"
	"net/http"
	"time"
)

// Simulate a heavy task (like processing data)
func heavyTask(taskID int, done chan<- string) {
	fmt.Printf("Task %d started...\n", taskID)
	time.Sleep(5 * time.Second) // Simulate processing time
	done <- fmt.Sprintf("Task %d completed!", taskID)
}

func handler(w http.ResponseWriter, r *http.Request) {
	done := make(chan string)

	// Simulate task ID based on time
	taskID := time.Now().Unix()

	// Start task in the background (goroutine)
	go heavyTask(int(taskID), done)

	fmt.Fprintf(w, "Task %d is running in the background.\n", taskID)

	// Log completion message when done (not blocking the client)
	go func() {
		result := <-done
		fmt.Println(result)
	}()
}

func main() {
	http.HandleFunc("/start-task", handler)
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
