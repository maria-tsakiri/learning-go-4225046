package main

import "fmt"

func main() {
	i1, i2, i3 := 1, 2, 3
	intSum := i1 + i2 + i3
	fmt.Println("Sum of integers:", intSum)

	// binary format is where the floats are stored. .9999 . Get the value with lack of precision. Bigdecimal fixes this for java
	// For go what do we have?
	f1, f2, f3 := 1.7, 21.89, 3.92
	floatSum := f1 + f2 + f3
	fmt.Println("Sum of floats:", floatSum)

	total := (float64(intSum)) + floatSum
	fmt.Println("total float sum is ", total)

	fmt.Println("total multiplication is ", float64(intSum)*floatSum)
}
