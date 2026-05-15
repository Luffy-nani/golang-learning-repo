package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println("Value of i:", i)
	}
	//The above is a simple for loop that initializes the variable i to 0, checks if i is less than 5, and increments i by 1 in each iteration. The loop will print the value of i in each iteration until i reaches 5.

	//The for loop can also be used as a while loop by omitting the initialization and post statements. For example:
	j := 0
	for j < 5 {
		fmt.Println("Value of j:", j)
		j++
	}
	//The above is a for loop that behaves like a while loop. It initializes the variable j to 0, checks if j is less than 5, and increments j by 1 in each iteration. The loop will print the value of j in each iteration until j reaches 5.

	//for strings- if there are special characters use range to iterate over the string. For example:
	str := "Hello, 世界"
	for index, char := range str {
		fmt.Printf("Character at index %d: %c\n", index, char)
	}

	//this is UTF-8 encoded string, it contains both ASCII characters and non-ASCII characters. The range loop will iterate over each character in the string, and the index variable will hold the byte index of the character, while the char variable will hold the Unicode code point of the character. The output will show the character at each index in the string.It contains 4 bytes for the non-ASCII characters, so the index will increment by 4 for each non-ASCII character.

}
