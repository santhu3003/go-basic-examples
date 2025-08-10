package main

import "fmt"

func main() {

	/* infinite loop example
	this loop will run indefinitely until manually stopped

	for {
		var userName string

		fmt.Println("Enter your name:")
		fmt.Scanln(&userName)
		fmt.Println("Hello,", userName)
	} */

	// Example of a for loop with a condition

	for i := 0; i < 5; i++ {
		fmt.Println("Iteration:", i)
	}

	// Example of a while-like loop
	i := 0
	for i < 5 {
		fmt.Println("While-like iteration:", i)
		i++
	}

	//Looping the range of a slice
	numbers := []int{1, 2, 3, 4, 5}
	for index, value := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}
}
