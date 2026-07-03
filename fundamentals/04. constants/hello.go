package main

import "fmt"

const HOST string = "localhost"

func main(){
	fmt.Println("Host:", HOST)

	const AppName string = "MyApp"
	fmt.Println("Application Name:", AppName)
	
	// Uncommenting the following line will cause a compile-time error
	// because constants cannot be reassigned.
	//	HOST = HOST + ":8080"
	fmt.Println("Host with port:", HOST)

}