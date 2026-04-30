package service

import (
	"fmt"
	"strings"

	"library-system/internal/models"
)

type Library struct {
	Books        map[int]*models.Book
	Members      map[int]*models.Member
	NextBookID   int
	NextMemberID int
}

func NewLibrary() *Library {
	return &Library{
		Books:        make(map[int]*models.Book),
		Members:      make(map[int]*models.Member),
		NextBookID:   1,
		NextMemberID: 1,
	}
}

// ---------------- FUNCTIONS ----------------

func (l *Library) AddBook(title, author string, copies int) {
	book := &models.Book{
		ID:        l.NextBookID,
		Title:     title,
		Author:    author,
		Total:     copies,
		Available: copies,
	}

	l.Books[l.NextBookID] = book

	fmt.Printf("Book \"%s\" by %s added with book ID %d (%d copies)\n",
		title, author, book.ID, copies)

	l.NextBookID++
}

func (l *Library) RegisterMember(name string) {
	member := &models.Member{
		ID:            l.NextMemberID,
		Name:          name,
		BorrowedBooks: make(map[int]int),
	}

	l.Members[l.NextMemberID] = member

	fmt.Printf("Member registered with member ID %d: %s\n",
		member.ID, name)

	l.NextMemberID++
}

func (l *Library) BorrowBook(memberID, bookID int) {
	member, ok := l.Members[memberID]
	if !ok {
		fmt.Printf("Member ID %d not found\n", memberID)
		return
	}

	book, ok := l.Books[bookID]
	if !ok {
		fmt.Printf("Book ID %d not found\n", bookID)
		return
	}

	totalBorrowed := 0
	for _, c := range member.BorrowedBooks {
		totalBorrowed += c
	}

	if totalBorrowed >= 3 {
		fmt.Println("Cannot borrow book: Borrowing limit reached")
		return
	}

	if book.Available == 0 {
		fmt.Println("Cannot borrow book: No copies available")
		return
	}

	book.Available--
	member.BorrowedBooks[bookID]++

	fmt.Printf("Book \"%s\" borrowed by member %d\n",
		book.Title, memberID)
}

func (l *Library) ReturnBook(memberID, bookID int) {
	member, ok := l.Members[memberID]
	if !ok {
		fmt.Printf("Member ID %d not found\n", memberID)
		return
	}

	book, ok := l.Books[bookID]
	if !ok {
		fmt.Printf("Book ID %d not found\n", bookID)
		return
	}

	count, exists := member.BorrowedBooks[bookID]
	if !exists || count == 0 {
		fmt.Println("Cannot return book: Book not borrowed by member")
		return
	}

	book.Available++
	member.BorrowedBooks[bookID]--

	if member.BorrowedBooks[bookID] == 0 {
		delete(member.BorrowedBooks, bookID)
	}

	fmt.Printf("Book \"%s\" returned by member %d\n",
		book.Title, memberID)
}

func (l *Library) CheckAvailability(bookID int) {
	book, ok := l.Books[bookID]
	if !ok {
		fmt.Printf("Book ID %d not found\n", bookID)
		return
	}

	word := "copies"
	if book.Available == 1 {
		word = "copy"
	}

	fmt.Printf("Book ID %d availability: %d %s available\n",
		bookID, book.Available, word)
}

func (l *Library) DisplayMemberBooks(memberID int) {
	member, ok := l.Members[memberID]
	if !ok {
		fmt.Printf("Member ID %d not found\n", memberID)
		return
	}

	if len(member.BorrowedBooks) == 0 {
		fmt.Printf("Member %d has no borrowed books\n", memberID)
		return
	}

	var result []string
	for id := range member.BorrowedBooks {
		book := l.Books[id]
		result = append(result,
			fmt.Sprintf("\"%s\" (ID: %d)", book.Title, id))
	}

	fmt.Printf("Member %d books: %s\n",
		memberID, strings.Join(result, ", "))
}

func (l *Library) DisplayLibraryStatus() {
	total, available := 0, 0

	for _, book := range l.Books {
		total += book.Total
		available += book.Available
	}

	fmt.Printf("Library Status - Total books: %d, Borrowed: %d, Available: %d\n",
		total, total-available, available)
}

func (l *Library) DisplayMembers() {
	if len(l.Members) == 0 {
		fmt.Println("No members registered")
		return
	}

	fmt.Println("Registered Members:")

	for _, member := range l.Members {
		fmt.Printf("ID: %d, Name: %s\n", member.ID, member.Name)
	}
}
