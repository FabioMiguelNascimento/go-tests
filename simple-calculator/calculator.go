package main

/*
 * Simple calculator script
 * 07/07/2026 - 21:34
 */

import (
	"errors"
	"fmt"
)

func main() {

	result, error := calc(10, 2, Div)
	if error != nil {
		fmt.Println(error)
	}
	fmt.Println("==Result==")
	fmt.Println(result)
}

type Operator int

const (
	Sum Operator = iota
	Sub
	Div
	Mul
)

func calc(first, second int, operator Operator) (int, error) {
	var result int
	switch operator {
	case Sum:
		result = first + second
	case Sub:
		result = first - second
	case Mul:
		result = first * second
	case Div:
		if second == 0 {
			return 0, errors.New("Cant divide by 0")
		}
		result = first / second
	default:
		return 0, fmt.Errorf("Operator %d not found", operator)
	}
	return result, nil
}
