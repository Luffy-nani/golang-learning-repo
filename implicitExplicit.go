package main

import "fmt"

func main() {
	y := 10 //implicit declaration, the type of y is inferred from the value assigned to it, which is int in this case.

	var x int = 20 //explicit declaration, the type of x is explicitly specified as int.

	z := uint8(255) //explicit declaration with type conversion, the value 255 is explicitly converted to uint8 type.

	fmt.Println("Value of y:", y)
	fmt.Println("Value of x:", x)
}

//difference between println and Printf is that Println adds a newline character at the end of the output, while Printf does not. Printf allows you to format the output using format specifiers, while Println simply prints the values as they are. For example:

//fmt.Printf("Value of y: %d\n", y) //using Printf with format specifier for integer
//fmt.Println("Value of y:", y) //using Println without format specifier

//sprintf is used to format a string and return it as a value, rather than printing it to the console. It works similarly to Printf, but instead of printing the formatted string, it returns it as a string value. For example:

//formattedString := fmt.Sprintf("Value of y: %d", y) //using Sprintf to format a string
//fmt.Println(formattedString) //printing the formatted string
