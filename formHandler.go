package main

import (
	"fmt"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		fmt.Fprintln(w, `
		<!DOCTYPE html>
		<html>
		<head><title>Form Example</title></head>
		<body>
			<h1>Contact Form</h1>
			<form method="POST" action="/form">
				<input type="text" name="name" placeholder="Enter your name"/><br/>
				<input type="email" name="email" placeholder="Enter your email"/><br/>
				<textarea name="message" placeholder="Enter your message"></textarea><br/>
				<input type="submit" value="Send"/>
			</form>
		</body>
		</html>
		`)
	} else if r.Method == "POST" {
		name := r.FormValue("name")
		email := r.FormValue("email")
		message := r.FormValue("message")

		if name == "" || email == "" || message == "" {
			http.Error(w, "All fields (name, email, message) are required", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, `<!DOCTYPE html>
		<html>
		<head><title>Thanks</title></head>
		<body>
			<h1>Thanks, %s!</h1>
			<p>We received your message from <strong>%s</strong>:</p>
			<blockquote>%s</blockquote>
		</body>
		</html>`, name, email, message)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	// Redirect root "/" to "/form"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/form", http.StatusSeeOther)
	})

	// Handle the form
	http.HandleFunc("/form", formHandler)

	fmt.Println("Server running on localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("ListenAndServe error: ", err)
	}
}
