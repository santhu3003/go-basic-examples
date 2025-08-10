package main

import "fmt"

func main() {
	// This is a placeholder for the main function.

	var userName string
	var userAge int
	userName = "Alice"
	userAge = 30
	fmt.Printf("User Name: %s\n", userName)
	fmt.Printf("User Age: %d\n", userAge)

	var age uint = 1
	fmt.Print("Age in unsigned integer: ", age, "\n")

	var pi float32 = 3.14
	fmt.Printf("Value of Pi: %.2f\n", pi)

	//other way of declaring variables
	//using short variable declaration we cant  creatae constants and global variables
	country := "USA"
	fmt.Printf("Country: %s\n", country)

	var inputUserName string
	var inputUserAge int
	var inputUserCountry string
	fmt.Print("Enter your name, age, and country: ")
	fmt.Scan(&inputUserName, &inputUserAge, &inputUserCountry)

	fmt.Printf("Input User Name: %s, Age: %d, Country: %s\n", inputUserName, inputUserAge, inputUserCountry)

}
