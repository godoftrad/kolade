package main

import (
	"fmt"
	"log"
	"net/http"

)

// appError holds both a developer-friendly and user-friendly error
type appError struct {
	Error   error  // the actual error (for logs)
	Message string // message shown to the user
	Code    int    // HTTP status code
}

// appHandler is a function type that can return an *appError
type appHandler func(http.ResponseWriter, *http.Request) *appError

// ServeHTTP lets appHandler work with http.Handle
func (fn appHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if e := fn(w, r); e != nil {
		// Log detailed error for developers
		log.Printf("ERROR: %v", e.Error)
		// Show friendly message to user
		http.Error(w, e.Message, e.Code)
	}
}

// Custom error type
type NegativeNumberError float64

func (n NegativeNumberError) Error() string {
	return fmt.Sprintf("cannot take square root of negative number: %g", float64(n))
}

// Function that might fail
func Sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, NegativeNumberError(x)
	}
	// pretend this is a real square root calculation
	return x * 0.5, nil
}

// Example HTTP handler
func calculateHandler(w http.ResponseWriter, r *http.Request) *appError {
	result, err := Sqrt(-9) // forcing an error for demo
	if err != nil {
		return &appError{
			Error:   err,                               // real error
			Message: "Sorry, invalid number provided.", // user-friendly
			Code:    http.StatusBadRequest,
		}
	}
	fmt.Fprintf(w, "Result: %f", result)
	return nil
}

func main() {
	http.Handle("/calc", appHandler(calculateHandler))

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
	_, err := os.Open("filename.txt")
	if err != nil {
		return fmt.Errorf("failed to open file %w", err)

	}
	defer f.Close()
