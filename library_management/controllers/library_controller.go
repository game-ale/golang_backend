// Package controllers contains the user interface logic for the Library Management System.
// It connects the user (via console input) with the "services" (business logic)
// and "models" (data structures like Book and Member).
package controllers

// Import necessary packages
import (
	"bufio"                           // For buffered reading from input (keyboard in this case)
	"fmt"                             // For printing messages to the console
	model "library_management/models" // Import the models package (aliased as model)
	"library_management/services"     // Import the services package (business logic)
	"os"                              // For access to operating system features (like stdin)
	"strconv"                         // For converting strings to integers
	"strings"                         // For working with string operations (e.g., trimming)
)

// RunConsole is the main interactive console loop for the Library Management System.
// It continuously prompts the user with a menu and performs actions based on user input.
// The library parameter is a pointer to a Library struct from the services layer.
func RunConsole(library *services.Library) {
	// Create a buffered reader to capture user input from the keyboard
	reader := bufio.NewReader(os.Stdin)

	// Infinite loop until the user chooses "0" (Exit)
	for {
		// Print the main menu
		fmt.Println("\n--- Library Management System ---")
		fmt.Println("1. Add Book")
		fmt.Println("2. Remove Book")
		fmt.Println("3. Borrow Book")
		fmt.Println("4. Return Book")
		fmt.Println("5. List Available Books")
		fmt.Println("6. List Borrowed Books by Member")
		fmt.Println("7. Add Member")
		fmt.Println("0. Exit")
		fmt.Print("Select option: ")

		// Read user input as a string
		optionStr, _ := reader.ReadString('\n')
		// Convert it into an integer (after trimming spaces/newlines)
		option, _ := strconv.Atoi(strings.TrimSpace(optionStr))

		// Decide what to do based on the option chosen
		switch option {
		case 1:
			// Add a new book
			fmt.Print("Enter Book ID: ")
			id := readInt(reader) // Helper function to read integer input
			fmt.Print("Enter Title: ")
			title := readLine(reader) // Helper function to read string input
			fmt.Print("Enter Author: ")
			author := readLine(reader)
			// Add the book to the library
			library.AddBook(model.Book{ID: id, Title: title, Author: author})
			fmt.Println("Book added.")

		case 2:
			// Remove a book by ID
			fmt.Print("Enter Book ID to remove: ")
			id := readInt(reader)
			library.RemoveBook(id)
			fmt.Println("Book removed.")

		case 3:
			// Borrow a book
			fmt.Print("Enter Book ID to borrow: ")
			bookID := readInt(reader)
			fmt.Print("Enter Member ID: ")
			memberID := readInt(reader)
			// Attempt to borrow the book (may fail if unavailable or member invalid)
			if err := library.BorrowBook(bookID, memberID); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case 4:
			// Return a book
			fmt.Print("Enter Book ID to return: ")
			bookID := readInt(reader)
			fmt.Print("Enter Member ID: ")
			memberID := readInt(reader)
			// Attempt to return the book (may fail if mismatched)
			if err := library.ReturnBook(bookID, memberID); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case 5:
			// List all available (not borrowed) books
			fmt.Println("Available Books:")
			for _, b := range library.ListAvailableBooks() {
				fmt.Printf("ID: %d | Title: %s | Author: %s\n", b.ID, b.Title, b.Author)
			}

		case 6:
			// List all borrowed books for a specific member
			fmt.Print("Enter Member ID: ")
			memberID := readInt(reader)
			fmt.Println("Borrowed Books:")
			
			for _, b := range library.ListBorrowedBooks(memberID) {
				fmt.Printf("ID: %d | Title: %s | Author: %s\n", b.ID, b.Title, b.Author)
			}

		case 7:
			// Add a new member
			fmt.Print("Enter Member ID: ")
			id := readInt(reader)
			fmt.Print("Enter Member Name: ")
			name := readLine(reader)
			// Initialize the new member with an empty borrowed books slice
			library.Members[id] = model.Member{
				ID:            id,
				Name:          name,
				BorrowedBooks: make([]model.Book, 0),
			}
			fmt.Println("Member added.")

		case 0:
			// Exit the program
			fmt.Println("Goodbye!")
			return

		default:
			// Invalid input handling
			fmt.Println("Invalid option.")
		}
	}
}

// readInt reads a line of input from the console, trims it,
// and converts it to an integer. It ignores errors (for simplicity).
func readInt(reader *bufio.Reader) int {
	text, _ := reader.ReadString('\n')            // Read user input until Enter
	num, _ := strconv.Atoi(strings.TrimSpace(text)) // Convert input string to integer
	return num
}

// readLine reads a line of text input from the console, trims spaces and newlines,
// and returns it as a string. It ignores errors (for simplicity).
func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n') // Read user input until Enter
	return strings.TrimSpace(text)     // Remove leading/trailing spaces and newline
}
