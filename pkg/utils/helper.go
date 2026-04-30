package utils

import "fmt"

// FormatBook prints book info in consistent format
func FormatBook(title string, id int) string {
	return fmt.Sprintf("\"%s\" (ID: %d)", title, id)
}

// Pluralize helper (copy vs copies)
func Pluralize(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
