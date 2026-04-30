package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"library-system/internal/parser"
	"library-system/internal/service"
)

func main() {
	lib := service.NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("📚 Library Management CLI")
	fmt.Println("Type 'exit' to quit")

	for {
		fmt.Print("> ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if input == "exit" {
			fmt.Println("Exiting...")
			break
		}

		tokens := parser.Parse(input)

		switch tokens[0] {

		case "add_book":
			if len(tokens) < 4 {
				fmt.Println("Invalid command")
				continue
			}
			copies, _ := strconv.Atoi(tokens[3])
			lib.AddBook(tokens[1], tokens[2], copies)

		case "register_member":
			lib.RegisterMember(tokens[1])

		case "borrow_book":
			mID, _ := strconv.Atoi(tokens[1])
			bID, _ := strconv.Atoi(tokens[2])
			lib.BorrowBook(mID, bID)

		case "return_book":
			mID, _ := strconv.Atoi(tokens[1])
			bID, _ := strconv.Atoi(tokens[2])
			lib.ReturnBook(mID, bID)

		case "check_availability":
			bID, _ := strconv.Atoi(tokens[1])
			lib.CheckAvailability(bID)

		case "display_member_books":
			if len(tokens) < 2 {
				fmt.Println("Usage: display_member_books {member_id}")
				continue
			}
			mID, err := strconv.Atoi(tokens[1])
			if err != nil {
				fmt.Println("Invalid member ID")
				continue
			}
			lib.DisplayMemberBooks(mID)

		case "display_library_status":
			lib.DisplayLibraryStatus()

		case "display_members":
			lib.DisplayMembers()

		default:
			fmt.Println("Unknown command")
		}
	}
}
