package main

import "fmt"

// students holds all the records of added students.
var students []Student

// choice stores the user's selected menu option.
var choice int

// Student represents the details of a student.
type Student struct {
	ID    int    // ID is the unique identification number of the student.
	Name  string // Name is the student's full name.
	Age   int    // Age is the student's age.
	Class string // Class is the class or level of the student.
}

// addStudent collects input from the user and adds a new student to the list.
func addStudent() {
	var id int
	var name string
	var age int
	var className string

	fmt.Println("\n=== Add New Student ===")

	fmt.Print("Enter Student ID: ")
	fmt.Scanln(&id)

	fmt.Print("Enter Student Name: ")
	fmt.Scanln(&name)

	fmt.Print("Enter Age: ")
	fmt.Scanln(&age)

	fmt.Print("Enter Class: ")
	fmt.Scanln(&className)

	student := Student{
		ID:    id,
		Name:  name,
		Age:   age,
		Class: className,
	}

	students = append(students, student)

	fmt.Println("Student added successfully!")
}

// viewStudents displays all students currently in the records.
func viewStudents() {
	fmt.Println("\n=== View All Students ===")

	if len(students) == 0 {
		fmt.Println("No student records found.")
		return

	}

	for i, student := range students {
		fmt.Printf("\nStudent %d\n", i+1)
		fmt.Printf("ID: %d\n", student.ID)
		fmt.Printf("Name: %s\n", student.Name)
		fmt.Printf("Age: %d\n", student.Age)
		fmt.Printf("Class: %s\n", student.Class)
	}
}

// searchStudentByID searches for and displays a student based on the given ID.
func searchStudentByID() {
	fmt.Println("\n--- Search Student by ID ---")

	var searchID int
	fmt.Print("Enter Student ID to search: ")
	fmt.Scanln(&searchID)

	found := false

	for _, student := range students {
		if student.ID == searchID {
			fmt.Println("\nStudent Found:")
			fmt.Printf("ID: %d\n", student.ID)
			fmt.Printf("Name: %s\n", student.Name)
			fmt.Printf("Age: %d\n", student.Age)
			fmt.Printf("Class: %s\n", student.Class)
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Student not found.")
	}
}

// main is the entry point of the program and handles user interaction through a menu.
func main() {
	for {
		fmt.Println("===WELCOME TO .godoftrad'S STUDENT's RECORD MANAGER===")
		fmt.Println("====1. Add Student===")
		fmt.Println("====2. View Student===")
		fmt.Println("====3. Search Student By ID===")
		fmt.Println("====4. Exit====")

		fmt.Print("Enter your choice: ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			addStudent()
		case 2:
			viewStudents()
		case 3:
			searchStudentByID()
		case 4:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please enter a number between 1 and 4.")
		}
	}
}
