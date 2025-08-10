package main

import "fmt"

func main() {
	//this is an example for if and else usage in go

	var userName string
	fmt.Println("Enter your name:")
	fmt.Scanln(&userName)

	var userAge int
	fmt.Println("Enter your age:")
	fmt.Scanln(&userAge)
	var ageValidation bool = userAge < 18
	if ageValidation {
		fmt.Printf("Hello %s, you are a minor.\n", userName)

	} else {
		fmt.Printf("Hello %s, you are an adult.\n", userName)
	}

}
