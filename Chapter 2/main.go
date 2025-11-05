package main

import (
	"fmt"
	"strconv"
)

func main() {
	var num1 = 5      // type inferred int
	var num2 int = 27 // explicity typed int

	fmt.Println(num1)
	fmt.Println(num2)

	var input string
	fmt.Print("Please enter your age: ")
	fmt.Scanf("%s", &input)
	age, err := strconv.Atoi(input) // Convert string to int
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Your age is:", age)
	}

	queue := 6
	name := "Aaron"
	s := fmt.Sprintf("%s, your queue number is %d", name, queue) // Use Sprintf to do conversion based on formatting verbs
	fmt.Println(s)
}
