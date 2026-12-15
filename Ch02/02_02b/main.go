package main

import (
	"fmt"
)

func main() {

	str1 := "The quick red fox"
	str2 := "jumped over"
	str3 := "the lazy brown dog."
	aNumber := 42

	fmt.Println("Hello from Go!", str1, str2, str3, aNumber)
	stringLen, err := fmt.Print("Number is: ", aNumber, "\n")
	if err != nil {
		fmt.Println("Error occurred:", err)
	}
	if stringLen > 0 {
		fmt.Printf("Number of characters printed: %v\n", stringLen)
		fmt.Printf("Type of stringLen: %T\n", stringLen)
	}
}
