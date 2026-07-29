package menus

import (
	"fmt"
	"library/models"
)

func ListBook(book models.Book) {
	fmt.Println()
	fmt.Println("---------")
	fmt.Println(book.Id, "-", book.Name)
	fmt.Println("author:", book.Author)
	fmt.Println("---------")
}
