package ui

import (
	"bufio"
	"fmt"
	"library/modules/books"
	"library/ui/menus"
	"os"
	"strconv"
	"strings"
)

func ShowBooks(controller *books.BookController) {
	books, err := controller.GetAll()
	if err != nil {
		fmt.Println(err)
		return
	}

	menus.ListBooks(books)
}

func ShowBookById(controller *books.BookController) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Book ID:")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	id, _ := strconv.Atoi(input)

	book, err := controller.GetById(id)
	if err != nil {
		fmt.Println(err)
		return
	}

	menus.ListBook(*book)
}

func ShowBookByAuthor(controller *books.BookController) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Book author: ")

	author, _ := reader.ReadString('\n')
	author = strings.TrimSpace(author)

	books, err := controller.GetByAuthor(author)
	if err != nil {
		fmt.Println(err)
		return
	}

	if books == nil {
		fmt.Println("Book not found")
	}

	menus.ListBooks(books)
}

func ShowBookByName(controller *books.BookController) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Book name:")

	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	books, err := controller.GetByName(name)
	if err != nil {
		fmt.Println(err)
		return
	}

	if books == nil {
		fmt.Println("Book not found")
	}

	menus.ListBooks(books)
}
