package main

import (
	"fmt"
)

// This program demonstrates variable declaration and initialization in Go.
// It shows how to declare variables of different types, including strings and integers,
// and how to use constants.
var globalVar string = "I am a global variable"

func main() {

	var greeting string = "Welcome to the Go programming world!"
	fmt.Println(greeting)

	var number int = 111
	fmt.Println(number)

	otherTypeOfString := "This is another way to declare a string variable."
	fmt.Println(otherTypeOfString)

	const year int16 = 2025
	fmt.Printf("Current Year: %v and next year will be %v\n", year, year+1)

	fmt.Printf("I'm Global Variable: %s\n", globalVar)
	testAccessToGlobalVar()
}

func testAccessToGlobalVar() {
	// This function demonstrates access to the global variable.
	fmt.Println("Accessing global variable from another function:", globalVar)
	globalVar = "Global variable modified!"
	fmt.Println("Modified global variable:", globalVar)
}
