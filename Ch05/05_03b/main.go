package main

import (
	"fmt"
	"time"
)

func main() {
	go say("Hello from the go routine!")
	fmt.Println("Hello from main function!")

	go func(message string) {
		time.Sleep(120 * time.Millisecond)
		fmt.Println(message)
	}("Hello from the anonymous function!")

	time.Sleep(2 * time.Second)
	fmt.Println("Main function is exiting.")
}

func say(message string) {
	time.Sleep(1 * time.Second)
	fmt.Println(message)
}
