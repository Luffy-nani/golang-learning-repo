package main

import "fmt"

func main() {
	x := 10
	if x > 5 {
		fmt.Println("x is greater than 5")
	} else {
		fmt.Println("x is less than or equal to 5")
	}

	//if-else if-else statement
	y := 15
	if y > 20 {
		fmt.Println("y is greater than 20")
	} else if y > 10 {
		fmt.Println("y is greater than 10 but less than or equal to 20")
	} else {
		fmt.Println("y is less than or equal to 10")
	}
}
