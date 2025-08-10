package main

import "fmt"

func main() {
	// This is a placeholder for the main function.
	// this file is used to array and slices usage in go.

	var names = []string{"Alice", "Bob", "Charlie"}
	fmt.Println("Names:", names[2])

	var numbers [10]int
	numbers[0] = 1
	numbers[1] = 2
	numbers[2] = 3
	numbers[3] = 4
	numbers[4] = 5
	numbers[5] = 6
	numbers[6] = 7
	numbers[7] = 8
	numbers[8] = 9
	numbers[9] = 10
	fmt.Println("Numbers:", numbers)

	// Example of a slice
	//slice uses append to add elements dynamically
	// slices are more flexible than arrays
	// they can grow and shrink in size
	// slices are reference types, so they point to the underlying array
	// when you pass a slice to a function, you are passing a reference to the underlying

	var sliceOfFruits []string
	sliceOfFruits = append(sliceOfFruits, "Apple")
	sliceOfFruits = append(sliceOfFruits, "Banana")
	sliceOfFruits = append(sliceOfFruits, "Cherry")
	fmt.Println("Slice of Fruits:", sliceOfFruits)
}
