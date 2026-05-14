package main

//import "fmt"

func main() {
	int8
	int16
	int32
	int64
	
	//The above are signed integers, they can hold both positive and negative values. The range of values they can hold depends on the number of bits they use. For example, int8 can hold values from -128 to 127, while int64 can hold values from -9223372036854775808 to 9223372036854775807.

	uint8
	uint16
	uint32
	uint64

	//The above are unsigned integers, they can only hold positive values. The range of values they can hold depends on the number of bits they use. For example, uint8 can hold values from 0 to 255, while uint64 can hold values from 0 to 18446744073709551615.

	float32
	float64

	//The above are floating-point numbers, they can hold decimal values. The precision of the values they can hold depends on the number of bits they use. For example, float32 can hold values with a precision of about 7 decimal places, while float64 can hold values with a precision of about 15 decimal places.

	byte //alias for uint8, it can hold values from 0 to 255

	rune //alias for int32, it can hold Unicode code points, which are used to represent characters in Go. The range of values it can hold is from 0 to 1114111.
	
	string='hello'

	

}