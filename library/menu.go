package library

import (
	"bufio"
	"fmt"
	"strings"
)

func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			title := strings.TrimSpace(scanner.Text())
			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			author := strings.TrimSpace(scanner.Text())

			err := lib.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})
			if err != nil {
				fmt.Println("ERROR: ", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("ERROR: ", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("ERROR: ", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No books found.")
				continue
			}
			for _, book := range books {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			fmt.Println("Returning to main menu...")
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}
