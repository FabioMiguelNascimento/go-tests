package ui

import "fmt"

func Menu() {
	fmt.Println(`
=#=#=#=#=#=#=#=#=#=#=
     Biblioteca
=#=#=#=#=#=#=#=#=#=#=

1 - List books
2 - Search by ID
3 - Search by author
4 - Seach by name
0 - Exit

Choose an option: `)
}
