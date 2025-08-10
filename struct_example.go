package main

import "fmt"

func main() {

	// this is the example for struct in go
	// structs are used to group related data together
	// we can define our own data types using structs
	// we can create instances of structs and access their fields using dot notation

	type Student struct {
		id          int
		studentName string
		age         int
		gender      string
	}
	// create an instance of Student struct
	student1 := Student{
		id:          1,
		studentName: "John Doe",
		age:         20,
		gender:      "Male",
	}

	// access the fields of the struct using dot notation
	fmt.Println("Student ID:", student1.id)
	fmt.Println("Student Name:", student1.studentName)
	fmt.Println("Student Age:", student1.age)
	fmt.Println("Student Gender:", student1.gender)
}
