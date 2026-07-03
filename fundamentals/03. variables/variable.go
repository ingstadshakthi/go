package main

import "fmt"

func main() {
	var greeting string // zero value of string is ""

	fmt.Println(greeting)	
	greeting = "Hello, World!"
	fmt.Println(greeting)

	var a, b int = 1, 2
	fmt.Println(a, b)

	email := "shakthivel@gmail.com"
	fmt.Println(email)
}