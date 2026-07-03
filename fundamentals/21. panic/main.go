package main

import "fmt"

func mightPanic(shouldPanic bool) {
	if shouldPanic {
		panic("something went wrong in mightPanic")
	}

	fmt.Println("function executed without panic")
}

func recoverable() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	mightPanic(true)
	fmt.Println("This line will not be executed if panic occurs")

}

func main() {

	// mightPanic(false)
	// mightPanic(true)
	recoverable()

}
