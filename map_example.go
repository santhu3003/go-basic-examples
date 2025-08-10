package main

func main() {
	// this is an exmaple for map usage in go
	// maps are unordered collections of key-value pairs
	// we can access, add, update and delete elements in a map using keys
	// we can also iterate over a map using for range loop

	var studentData = make(map[string]string) // create a map with string keys and string values
	studentData["santhosh"] = "kumar"         // add a key-value pair to the map
	studentData["john"] = "doe"               // add another key-value pair to the
	studentData["alice"] = "smith"            // add another key-value pair to the map

	// iterate over the map using for range loop
	for key, value := range studentData {
		println(key, value)
	}
	// access a value using its key
	println("Value for key 'santhosh':", studentData["santhosh"])
	// update a value using its key
	studentData["santhosh"] = "updated value"
	println("Updated value for key 'santhosh':", studentData["santhosh"])
	// delete a key-value pair from the map
	delete(studentData, "john")
	println("After deleting key 'john':", studentData)
}
