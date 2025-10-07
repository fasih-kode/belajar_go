package main

import "fmt"

func main() {
	fmt.Println("There is a sign near the entrance that the reads 'No Minors'. ")
	var age = 41
	var minors = age < 18
	fmt.Printf("At age %v, am I minors? %v\n", age, minors)
}
