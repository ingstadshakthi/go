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

	shakthivel.Position = "SSE"

	fmt.Println(shakthivel.Position)
}
