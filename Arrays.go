package main

import "fmt"

func main() {
	// Declaring and initializing an array of integers with a length of 5
	var arr [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array:", arr)

	// Accessing elements of the array
	fmt.Println("First element:", arr[0])
	fmt.Println("Third element:", arr[2])
	// Modifying an element of the array
	arr[1] = 10
	fmt.Println("Modified Array:", arr)
	// Declaring and initializing an array of strings with a length of 3
	var strArr [3]string = [3]string{"Hello", "World", "Go"}
	fmt.Println("String Array:", strArr)
	// Accessing elements of the string array
	fmt.Println("First string:", strArr[0])
	fmt.Println("Second string:", strArr[1])

	// Modifying an element of the string array
	strArr[2] = "Programming"
	fmt.Println("Modified String Array:", strArr)

	//nested arrays (arrays of arrays)
	var nestedArr [2][3]int = [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println("Nested Array:", nestedArr)
	fmt.Println("Element at [0][1]:", nestedArr[0][1]) // Accessing element in nested array
	// Modifying an element in the nested array
	nestedArr[1][2] = 10
	fmt.Println("Modified Nested Array:", nestedArr)

	//looping through an array
	fmt.Println("Looping through Array:")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("Element at index %d: %d\n", i, arr[i])
	}

	//nested loop for nested arrays
	fmt.Println("Looping through Nested Array:")
	for i := 0; i < len(nestedArr); i++ {
		for j := 0; j < len(nestedArr[i]); j++ {
			fmt.Printf("Element at [%d][%d]: %d\n", i, j, nestedArr[i][j])
		}
	}

	//passing arrays to functions
	fmt.Println("Passing Array to Function:")
	printArray(arr)

	fmt.Println("Passing Nested Array to Function:")
	printNestedArray(nestedArr)

	//note that when you pass an array to a function, it is passed by value, meaning that a copy of the array is created and any modifications made to the array within the function will not affect the original array outside the function. To modify the original array, you can pass a pointer to the array instead.

}
