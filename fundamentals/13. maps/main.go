package main

import "fmt"

func main() {
	studentGrades := map[string]int{
		"Shakthi": 80,
		"vel":     85,
		"S":       70,
	}

	fmt.Println(studentGrades)
	studentGrades["Shakthi"] = 90
	fmt.Println(studentGrades)

	shakthiMarks, ok := studentGrades["Shakthi"]
	if ok {
		fmt.Println("Shakthi Marks is ", shakthiMarks)
	}else{
		fmt.Println("Shakthi Marks not found")
	}

	if value, ok := studentGrades["vel"]; ok {
		fmt.Println("vel marks is ", value)
	}

	delete(studentGrades, "Shakthi")
	fmt.Println(studentGrades)




}
