package main

import "fmt"

// Normal Implementation
// func sum(numbers ...int) int {
// 	total := 0
// 	for _, number := range numbers {
// 		total += number
// 	}
// 	return total
// }

// Generic Implementation
func sum[T int | float64](numbers ...T) T {
	var total T
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	fmt.Println(sum(1, 2, 3, 4, 5))
	fmt.Println(sum(1.2, 2.2, 3.2, 4.2, 5.2))
}
