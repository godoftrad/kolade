package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Note structure to hold a note's title and content
type Note struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// File where notes will be saved
const notesFile = "notes.json"

// Function to stop program if an error happens
func handleError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// Get the full path of the notes file
func getNotesFilePath() string {
	cwd, err := os.Getwd() // get current folder
	handleError(err)

	return filepath.Join(cwd, notesFile) // join folder and file name
}

// Make sure notes file exists, if not create one
func ensureNotesFileExists(path string) {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		// Create file with empty JSON array
		err = os.WriteFile(path, []byte("[]"), 0644)
		handleError(err)
	}
	return
}

// Load all notes from file
func loadNotes(path string) []Note {
	data, err := os.ReadFile(path)
	handleError(err)

	var notes []Note
	// Convert JSON data to Go struct
	err = json.Unmarshal(data, &notes)
	handleError(err)
	return notes
}

// Save all notes back into file
func saveNotes(path string, notes []Note) {
	// Convert notes into JSON format
	data, err := json.MarshalIndent(notes, "", "  ")
	handleError(err)

	// Write JSON data into file
	err = os.WriteFile(path, data, 0644)
	handleError(err)
}

// Read user input
func readLine(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text()) // remove spaces
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return ""
}

// Add a new note
func addNote(path string) {
	title := readLine("Enter title: ")
	content := readLine("Enter content: ")

	notes := loadNotes(path)

	// Check if title already exists
	for _, n := range notes {
		if n.Title == title {
			fmt.Println("Note already exists")
			return
		}
	}
	// Create new note
	newNotes := Note{
		Title:   title,
		Content: content,
	}

	// Add to list
	notes = append(notes, newNotes)
	saveNotes(path, notes)
	fmt.Println("Added note!")
}

// View all notes
func viewAllNotes(path string) {
	notes := loadNotes(path)

	if len(notes) == 0 {
		fmt.Println("No notes found")
		return
	}
	fmt.Println("Notes: ")
	for i, n := range notes {
		fmt.Printf("%d. %s\n", i+1, n.Title)
	}
}

// View one note by title
func viewNotesByTitle(path string) {
	title := readLine("Enter the title of the note to view: ")
	notes := loadNotes(path)

	for _, n := range notes {
		if n.Title == title {
			fmt.Println("Note found!", n.Content)
			return
		}
	}
	fmt.Println("note not found")
}

// Search for notes by keyword
func searchNotesByKeyword(path string) {
	keyword := readLine("Enter keyword to search: ")

	notes := loadNotes(path)
	found := false

	for _, n := range notes {
		if strings.Contains(strings.ToLower(n.Title), strings.ToLower(keyword)) ||
			strings.Contains(strings.ToLower(n.Content), strings.ToLower(keyword)) {
			fmt.Println("-", n.Title)
			found = true
		}
	}

	if !found {
		fmt.Println("No notes found")
	}
}

// Update a note
func updateNote(path string) {
	title := readLine("Enter the title of the note to update: ")

	notes := loadNotes(path)
	index := -1

	// Find note by title
	for i, n := range notes {
		if n.Title == title {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Println("Note not found.")
		return
	}

	// Replace content
	newContent := readLine("Enter new content: ")
	notes[index].Content = newContent

	saveNotes(path, notes)
	fmt.Println("Notes updated!")
}

// Delete a note
func deleteNotes(path string) {
	var index int = -1

	title := readLine("Enter the title to delete: ")
	notes := loadNotes(path)

	// Find the note
	for i, n := range notes {
		if n.Title == title {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Println("No notes found")
		return
	}

	// Remove note from list
	notes = append(notes[:index], notes[index+1:]...)
	saveNotes(path, notes)
	fmt.Println("Deleted note!")
}

// Main program loop
func main() {
	for {
		path := getNotesFilePath()
		ensureNotesFileExists(path)

		// Menu options
		fmt.Println("====Welcome to my File Based Note App===")
		fmt.Println("1. Add Note")
		fmt.Println("2. View All Notes")
		fmt.Println("3. View Notes by Title")
		fmt.Println("4. Search Notes by Keyword")
		fmt.Println("5. Update Note")
		fmt.Println("6. Delete Note")
		fmt.Println("7. Exit")

		choice := readLine("Enter your choice: ")
		switch choice {
		case "1":
			addNote(path)
		case "2":
			viewAllNotes(path)
		case "3":
			viewNotesByTitle(path)
		case "4":
			searchNotesByKeyword(path)
		case "5":
			updateNote(path)
		case "6":
			deleteNotes(path)
		case "7":
			fmt.Println("Exiting goodbye!")
			return
		default:
			fmt.Println("Invalid Choice!")
		}
	}
}
