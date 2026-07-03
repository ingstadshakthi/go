package main

import "fmt"

func main() {

	names := []string{"Shakthi", "vel", "S"}
	fmt.Println(names)

	items := make([]int, 3, 5)
	fmt.Printf("Items: %v Len: %d Cap: %d\n", items, len(items), cap(items))

	items = append(items, 1, 2, 3)
	fmt.Printf("Items: %v Len: %d Cap: %d\n", items, len(items), cap(items))

	items = append(items, 4, 5)
	fmt.Printf("Items: %v Len: %d Cap: %d\n", items, len(items), cap(items))

	items = append(items, 6, 7, 8)
	fmt.Printf("Items: %v Len: %d Cap: %d\n", items, len(items), cap(items))

}
