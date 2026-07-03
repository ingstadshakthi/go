package main

import "fmt"

func main() {
	day := "Sunday"

	fmt.Println("Today is ", day)

	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("It's a weekday, lot of meetings")
	case "Saturday", "Sunday":
		fmt.Println("It's weekend")
	default:
		fmt.Println("Invalid day")
	}

	checkType := func(i interface{}) {
		switch v := i.(type) {
		case int:
			fmt.Printf("It's an integer: %d\n", v)
		case string:
			fmt.Printf("It's a string: %s\n", v)
		default:
			fmt.Printf("Unknown type: %T\n", v)
		}
	}

	checkType(42)
	checkType("Hello")
	checkType(3.14)
}
