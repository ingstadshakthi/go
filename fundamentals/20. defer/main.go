package main

import "fmt"

func simpleDefer() {
	fmt.Println("Function simpleDefer: Start")
	defer fmt.Println("Function simpleDefer: deferred")
	fmt.Println("Function simpleDefer: Last")
}

func lifoDefer() {
	fmt.Println("lifoDefer : Start")
	defer fmt.Println("lifoDefer : First deferred")
	defer fmt.Println("lifoDefer : Second deferred")
	fmt.Println("lifoDefer : Last")
}

func main() {
	simpleDefer()
	lifoDefer()
}
