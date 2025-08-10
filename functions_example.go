package main

import (
	"fmt"
	"go-basics-learning/helper"
)

var name string = "Alice"

func main() {
	// this is an example for function usage in go
	// functions are reusable blocks of code
	// they can take parameters and return values

	//function call without return value
	greetUser()
	greetUserWithAge(30)

	// calling function with parameter '
	// we are calling the function PrintNameWithParameter and passing a string argument
	// and its in same package so we can call it directly
	PrintNameWithParameter(name)

	// calling function from different package
	// we are calling the function PrintNameWithParameterInDifferentPackage from helper package
	// so we need to prefix the function name with package name
	helper.PrintNameWithParameterInDifferentPackage(name)

	//function with return value
	sum := addNumbers(5, 10)
	fmt.Printf("Sum: %d\n", sum)

	//function with multiple parameters and multiple return values
	sum, product := addAndMultiplyInput(3, 4)
	fmt.Printf("Sum: %d, Product: %d\n", sum, product)

}

func greetUser() {
	fmt.Printf("Hello, %s!\n", name)
}

// here we define a function that takes an integer parameter and used global variable
// it prints a greeting message with the user's name and age
func greetUserWithAge(age int) {
	fmt.Printf("Hello, %s! You are %d years old.\n", name, age)
}

func addNumbers(a int, b int) int {
	return a + b
}

func addAndMultiplyInput(a int, b int) (int, int) {
	sum := a + b
	product := a * b
	return sum, product
}
