package main

import "fmt"

type LogLevel int

const (levelTrace LogLevel = iota
	levelDebug
	levelInfo
	levelWarning
	levelError
	levelFatal
)

var levelNames = []string{
	"TRACE",
	"DEBUG",
	"INFO",
	"WARNING",
	"ERROR",
	"FATAL",
}

func (l LogLevel) String() string {
	if l < levelTrace || l > levelFatal {
		return "UNKNOWN"
	}
	return levelNames[l]
}

func printLog(level LogLevel) {
	fmt.Printf("[%d] %s\n", level, level.String())
}

func main() {
	printLog(levelTrace)
	printLog(levelDebug)
	printLog(levelInfo)
	printLog(levelWarning)
	printLog(levelError)
	printLog(levelFatal)
	printLog(7) 

}