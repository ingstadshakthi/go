package main

import "fmt"

func main() {

	// Modern way
	for i := range 5 {
		fmt.Println(i)
	}
	fmt.Println("----")
	// Traditional way
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	k := 0
	for k < 5 {
		fmt.Println(k)
		k++
	}
	fmt.Println("----")

	counter := 0
	for {
		if counter == 5 {
			break
		}

		if counter == 2 {
			counter++
			continue
		}
		fmt.Println(counter)
		counter++
	}

	items := []string{"apple", "banana", "cherry"}
	for index, item := range items {
		fmt.Printf("Index: %d, Item: %s\n", index, item)
	}

}
