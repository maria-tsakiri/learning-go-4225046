package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	fmt.Println("Hello ", name)

	fmt.Print("Enter a number")
	name, _ = reader.ReadString('\n')
	number, err := strconv.ParseFloat(strings.TrimSpace(name), 64)

	if err != nil {
		fmt.Println("Error occurred:", err)
	} else {
		fmt.Printf("You entered: %v\n", number)
	}
}
