package main

import (
	"fmt"
)

func main() {
	var p *int
	if p == nil {
		fmt.Println("p is nil")
	} else {
		fmt.Println("pointer value is", *p)
	}
	anInt := 42
	p = &anInt
	fmt.Println("pointer value is", *p)
	*p = 21
	fmt.Println("anInt is", anInt)
	fmt.Println("Pointers")
}
