package helper

import "fmt"

func PrintNameWithParameterInDifferentPackage(name string) {
	fmt.Printf("Hello, %s! we are in the different package and different function\n", name)
}
