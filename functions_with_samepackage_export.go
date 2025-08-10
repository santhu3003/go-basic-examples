package main

import "fmt"

func PrintNameWithParameter(name string) {
	fmt.Printf("Hello, %s! we are in the same package but calling different functions\n", name)
}
