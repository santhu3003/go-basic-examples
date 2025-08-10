package main

import "fmt"

func main() {
	// this example we go over switch statement usage in go

	var weekDay string
	fmt.Println("Enter the day of the week:")
	fmt.Scan((&weekDay))

	fmt.Println("User entered:", weekDay)
	switch weekDay {
	case "Monday":
		fmt.Println("Start of the work week.")
	case "Tuesday":
		fmt.Println("Second day of the work week.")
	case "Wednesday":
		fmt.Println("Midweek day.")
	case "Thursday":
		fmt.Println("Almost the weekend.")
	case "Friday":
		fmt.Println("Last day of the work week.")
	case "Saturday":
		fmt.Println("Weekend!")
	case "Sunday":
		fmt.Println("Rest day.")
	default:
		fmt.Println("Invalid day.")
	}
}
