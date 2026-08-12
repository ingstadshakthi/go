package main

import (
	"fmt"
	"strings"
)

func main() {
	s1 := "abc"
	s2 := strings.Clone(s1)
	fmt.Println(s1, s2)
	fmt.Println(s1 == s2)

	b := strings.Builder{}
	b.WriteString("Here is an example")
	b.WriteString(" of using a strings.Builder")
	fmt.Println(b.String())

	fmt.Println(strings.ToLower(s1))
	fmt.Println(strings.ToUpper(s2))

	s3 := "  Hello, World!   "
	fmt.Println(strings.Trim(s1, "a"))
	fmt.Println(strings.Trim(s1, " "))
	fmt.Println(strings.Trim(s3, " "))

}
