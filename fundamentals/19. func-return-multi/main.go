package main

import (
	"errors"
	"fmt"
	"strings"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

func splitName(fullname string) (firstName string, lastName string) {
	parts := strings.Split(fullname, " ")
	firstName = parts[0]
	lastName = parts[1]
	return
}

func main() {

	value, err := divide(4, 2)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(value)
	}

	fmt.Println(splitName("Shakthivel S"))

}
