package main

import "fmt"

const (logError = iota
	logWarning
	logInfo
	logDebug
	logFatal
)

const (
	sunday = iota
	monday
	tuesday
	wednesday
	thursday
	friday
	saturday
)

func main() {
	fmt.Println(sunday)
	fmt.Println(monday)
	fmt.Println(wednesday)
	fmt.Println(thursday)
	fmt.Println(friday)
	fmt.Println(saturday)
}
