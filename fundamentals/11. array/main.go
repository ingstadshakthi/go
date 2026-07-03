package main

import "fmt"

func main() {
	var numbers [2]int
	fmt.Printf("%+v\n", numbers)
	fmt.Println(numbers)

	numbers[0] = 1
	numbers[1] = 2
	fmt.Println(numbers)

	primes := [4]int{2, 3, 5, 7}

	// for i := 0 ; i < len(primes); i++ {
	// 	fmt.Printf("%d : %d\n", i, primes[i])
	// }

	for _, val := range primes {
		fmt.Println(val)
	}

	var matrix [2][3]int
	matrix[0][0] = 1
	matrix[0][1] = 2
	matrix[0][2] = 3
	matrix[1][0] = 4
	matrix[1][1] = 5
	matrix[1][2] = 6

	fmt.Println(matrix)
}
