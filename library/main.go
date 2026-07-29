package main

import (
	"bufio"
	"fmt"
	"library/modules/books"
	"library/ui"
	"os"
	"strconv"
	"strings"
)

func main() {
	repo := &books.JsonBookRepository{}
	controller := books.NewBookController(repo)

	loop(controller)
}

func loop(controller *books.BookController) {
	reader := bufio.NewReader(os.Stdin)
	for {
		var opt int
		ui.Menu()
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		opt, _ = strconv.Atoi(input)
		selectOption(controller, opt)
	}
}

func selectOption(controller *books.BookController, opt int) {
	switch opt {
	case 1:
		ui.ShowBooks(controller)
	case 2:
		ui.ShowBookById(controller)
	case 3:
		ui.ShowBookByAuthor(controller)
	case 4:
		ui.ShowBookByName(controller)
	default:
		fmt.Println("Invalid option")
	}
}
