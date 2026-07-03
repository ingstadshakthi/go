package main

import "fmt"

func main() {

	age := 10
	agePointer := &age
	fmt.Printf("age pointer: %d\n", agePointer)
	fmt.Printf("age pointer value: %d\n", *agePointer)
	fmt.Printf("age: %d \n", &age)

}
