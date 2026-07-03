package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("------Advanced Slicing Operations------")
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println("Original Slice: ", original)

	slice1 := original[2:5]
	fmt.Println("Slice 1 (original[2:5]): ", slice1)

	slice2 := original[:4]
	fmt.Println("Slice 2 (original[:4]): ", slice2)

	slice3 := original[5:]
	fmt.Println("Slice 3 (original[5:]): ", slice3)

	slice4 := original[:]
	fmt.Println("Slice 4 (original[:]): ", slice4)

	// Modifying the original slice
	original[3] = 100
	fmt.Println("After modifying original[3] to 100:")
	fmt.Println("Original Slice: ", original)
	fmt.Println("Slice 1: ", slice1)
	fmt.Println("Slice 2: ", slice2)
	fmt.Println("Slice 3: ", slice3)
	fmt.Println("Slice 4: ", slice4)

	fmt.Println("Contains 8 in slice4:", slices.Contains(slice4, 8))
}
