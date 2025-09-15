package services

import (
	"errors"                       // for returning error messages
	model "library_management/models" // alias "model" for the models package
)

// ----------------------
// INTERFACE DEFINITION
// ----------------------

// LibraryManagement is an interface that defines the contract
// for our library system. Any struct implementing this interface
// must provide these methods.
type LibraryManagement interface {
	AddBook(book model.Book)                   // Add a new book
	RemoveBook(bookID int)                     // Remove a book by ID
	BorrowBook(bookID, memberID int) error     // Borrow a book (assign to member)
	ReturnBook(bookID, memberID int) error     // Return a borrowed book
	ListAvailableBooks() []model.Book          // List books that are not borrowed
	ListBorrowedBooks(memberID int) []model.Book // List books borrowed by a specific member
}

// ----------------------
// LIBRARY STRUCT
// ----------------------

// Library implements LibraryManagement interface.
// It keeps track of:
//   - Books: all books in the library (map of bookID → Book struct)
//   - Members: all registered members (map of memberID → Member struct)
type Library struct {
	Books   map[int]model.Book   // stores books by ID
	Members map[int]model.Member // stores members by ID
}

// ----------------------
// CONSTRUCTOR
// ----------------------

// NewLibrary creates a new Library instance with empty maps.
func NewLibrary() *Library {
	return &Library{
		Books:   make(map[int]model.Book),
		Members: make(map[int]model.Member),
	}
}

// ----------------------
// METHODS IMPLEMENTATION
// ----------------------

// AddBook adds a new book to the library.
// All new books are set as "Available".
func (lib *Library) AddBook(book model.Book) {
	book.Status = "Available"
	lib.Books[book.ID] = book
}

// RemoveBook deletes a book from the library using its ID.
func (lib *Library) RemoveBook(bookID int) {
	delete(lib.Books, bookID)
}

// BorrowBook allows a member to borrow a book.
// Steps:
// 1. Check if the book exists.
// 2. Check if it is already borrowed.
// 3. Check if the member exists.
// 4. Mark the book as "Borrowed".
// 5. Add the book to the member's BorrowedBooks list.
func (lib *Library) BorrowBook(bookID, memberID int) error {
	book, exists := lib.Books[bookID]
	if !exists {
		return errors.New("book not found")
	}

	if book.Status == "Borrowed" {
		return errors.New("book is already borrowed")
	}

	member, exists := lib.Members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	// Update book status
	book.Status = "Borrowed"
	lib.Books[bookID] = book

	// Add book to member's borrowed list
	member.BorrowedBooks = append(member.BorrowedBooks, book)
	lib.Members[memberID] = member // ✅ update member back in map

	return nil
}

// ReturnBook allows a member to return a borrowed book.
// Steps:
// 1. Check if member exists.
// 2. Check if book exists.
// 3. Check if book is actually borrowed.
// 4. Remove the book from member's BorrowedBooks slice.
// 5. Mark book status back to "Available".
func (lib *Library) ReturnBook(bookID, memberID int) error {
	member, exists := lib.Members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	book, exists := lib.Books[bookID]
	if !exists {
		return errors.New("book not found")
	}

	if book.Status == "Available" {
		return errors.New("book is not currently borrowed")
	}

	// Remove book from member's borrowed list
	for idx, bk := range member.BorrowedBooks {
		if bk.ID == bookID {
			// Slice trick: remove element at index idx
			member.BorrowedBooks = append(member.BorrowedBooks[:idx], member.BorrowedBooks[idx+1:]...)
			break
		}
	}

	// Mark book as available again
	book.Status = "Available"
	lib.Books[bookID] = book
	lib.Members[memberID] = member // ✅ update member back in map

	return nil
}

// ListAvailableBooks returns all books whose status is "Available".
func (lib *Library) ListAvailableBooks() []model.Book {
	var availableBooks []model.Book
	for _, book := range lib.Books {
		if book.Status == "Available" {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}

// ListBorrowedBooks returns all books borrowed by a specific member.
// If member doesn't exist, return nil.
func (lib *Library) ListBorrowedBooks(memberID int) []model.Book {
	if member, exists := lib.Members[memberID]; exists {
		return member.BorrowedBooks
	}
	return nil
}
