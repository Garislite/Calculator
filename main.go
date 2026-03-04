package main

import (
	"fmt"
)

func main() {

	fmt.Println("=====================")
	fmt.Println("Welcome to calculator")
	fmt.Println("It's my first project")
	fmt.Println("=====================")

	var First int
	var Second int
	var Operator string

	fmt.Print("Enter first number: ")
	fmt.Scanln(&First)

	fmt.Print("Enter second number: ")
	fmt.Scanln(&Second)

	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scanln(&Operator)

	if Operator == "-" {
		fmt.Println("Result:", First-Second)
	} else if Operator == "+" {
		fmt.Println("Result:", First+Second)
	} else if Operator == "*" {
		fmt.Println("Result:", First*Second)
	} else if Operator == "/" {
		if Second == 0 {
			fmt.Println("Error: division by zero")
		} else {
			fmt.Println("Result:", First/Second)
		}
	} else {
		fmt.Println("Error: invalid operator")
	}
}
