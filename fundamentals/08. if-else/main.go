package main

import "fmt"


func main() {
	temp := 40
	if temp > 30 {
		fmt.Println("It's a hot day")
	} else if temp > 20 {
		fmt.Println("It's a nice day")
	} else {
		fmt.Println("It's a cold day")
	}


	userAccess := map[string]bool{
		"admin": true,
		"user":  false,
	}

	if hasAccess, ok := userAccess["admin"]; ok && hasAccess {
		fmt.Println("Admin has access")
	} else {
		fmt.Println("Admin does not have access")
	}

	if hasAccess, ok := userAccess["user"]; ok && hasAccess {
		fmt.Println("User has access")
	} else {
		fmt.Println("User does not have access")
	}
}