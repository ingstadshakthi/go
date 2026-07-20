package main

import "fmt"

type Person interface {
	getName() string
}

type Employee struct {
	ID   int
	name string
}

type BusinessPerson struct {
	ID   int
	name string
}

func (e Employee) getName() string {
	return e.name
}

func (b BusinessPerson) getName() string {
	return b.name
}

func displayPerson(p Person) {
	fmt.Println(p.getName())
}

func main() {
	e := Employee{ID: 1, name: "John Doe"}
	displayPerson(e)

	jane := BusinessPerson{ID: 2, name: "Jane Smith"}
	displayPerson(jane)
}
