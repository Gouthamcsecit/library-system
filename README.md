# 📚 Library Management System (Golang)

A production-style backend application built using Go that simulates a Library Management System.
It supports book inventory management, member registration, and borrowing/return workflows with proper validations.

---

## 🚀 Features

* Add books with multiple copies
* Register library members
* Borrow books with constraints:

  * Max 3 books per member
  * Cannot borrow unavailable books
* Return books with validation
* Check book availability
* View books borrowed by a member
* Display overall library status
* Interactive CLI support
* Unit tested business logic

---

## Project Structure

```
library-system/
│
├── cmd/                    # Entry point (CLI)
├── internal/
│   ├── models/             # Data models (Book, Member)
│   ├── service/            # Business logic
│   └── parser/             # Command parsing logic
│
├── pkg/
│   └── utils/              # Helper utilities
│
├── input.txt               # Sample input file
├── go.mod
└── README.md
```

---

## ⚙️ Installation & Setup

### 1. Clone the repository

```
git clone https://github.com/<your-username>/library-system.git
cd library-system
```

### 2. Initialize Go module

```
go mod tidy
```

---

##  Running the Application

### Option 1: Interactive CLI

```
go run ./cmd
```

Example commands:

```
add_book "The Great Gatsby" "F. Scott Fitzgerald" 2
register_member "Alice"
borrow_book 1 1
display_member_books 1
display_library_status
```

---

### Option 2: File Input Mode

```
go run ./cmd input.txt
```

---

## Running Tests

```
go test ./... -cover
```

---

## Sample Output

```
Book "The Great Gatsby" added with ID 1
Member registered with ID 1
Book borrowed successfully
Library Status - Total: 3, Borrowed: 2, Available: 1
```

---

## Business Rules

* Book IDs and Member IDs are auto-incremented
* Each member can borrow a maximum of 3 books
* Books must be available to borrow
* Members cannot return books they haven't borrowed

---

## Tech Stack

* Go (Golang)
* Standard Library
* CLI-based interaction

---

## Future Improvements

* REST API using Gin
* PostgreSQL integration
* Docker support
* Authentication & authorization
* Concurrency handling
* Web UI dashboard

---

## 👨‍💻 Author

Goutham M

