package main

import (
	"fmt"
)

func greet(name string) string {
	return "Hello " + name
}

func add(a int, b int) int {
	return a + b
}

func calcArea(height, width float64) float64 {
	if height < 0 || width < 0 {
		return 0
	}
	return height * width
}

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)

}

// closure example
func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func main() {
	fmt.Println(greet("Shakthivel S"))
	fmt.Println(add(5, 4))
	fmt.Println(calcArea(10, 20))
	fmt.Println(factorial(5))

	// closure
	nextInt := intSeq()
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())

	logger := func(msg string) {
		fmt.Println(msg)
	}

	logger("hello")
	logger("world")
}
