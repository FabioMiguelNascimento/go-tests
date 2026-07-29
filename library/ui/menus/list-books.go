package menus

import (
	"fmt"
	"library/models"
)

func ListBooks(books []models.Book) {
	fmt.Println("Listing books")
	for _, book := range books {
		ListBook(book)
	}
}
