package main

import (
	"fmt"
	"time"
)

type Employee struct {
	ID        int
	FirstName string
	LastName  string
	Position  string
	Salary    int
	IsActive  bool
	JoinedAt  time.Time
}

// VALUE Receiver
func (e Employee) FullName() string {
	return e.FirstName + " " + e.LastName
}

// VALUE Receiver
func (e Employee) Deactivate() {
	e.IsActive = false
}

// Pointer Receiver
func (e *Employee) DeactivatePtr() {
	e.IsActive = false
}

func main() {
	shakthivel := Employee{
		ID:        1,
		FirstName: "Shakthivel",
		LastName:  "vel",
		Position:  "SDE",
		Salary:    1000,
		IsActive:  true,
		JoinedAt:  time.Now(),
	}
	fmt.Println(shakthivel.FullName())

	fmt.Println(shakthivel)
	shakthivel.Deactivate()
	fmt.Println(shakthivel)
	shakthivel.DeactivatePtr()
	fmt.Println(shakthivel)

}
