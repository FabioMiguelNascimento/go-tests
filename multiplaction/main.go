package main

import (
	"fmt"
	"log"
)

/*
 * Simple Multiplacation Table script for loop testing
 * 07/07/2026 - 22:39
 */

func main() {
	genTables(1, 10)
}

func rows(number int) {
	for i := 1; i <= 10; i++ {
		result := number * i

		fmt.Printf("%d * %d = %d \n", i, number, result)
	}
}

func genTables(start,  limit int) {

	log.SetPrefix("genTables: ")
	log.SetFlags(0)
	for i := start ; i <= limit ; i++ {
		log.Printf("Table of %d", i)
		rows(i)
	}
}