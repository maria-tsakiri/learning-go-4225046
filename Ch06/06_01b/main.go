package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Files")
	file, err := os.Create("./OneString.txt")
	checkError(err)
	defer file.Close()
	lenght, err := io.WriteString(file, "Hello from the file!")
	checkError(err)
	fmt.Println("File length:", lenght)
	fmt.Println("Data inside the file:", readFile("./OneString.txt"))
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

func readFile(fileName string) string {
	file, err := os.ReadFile(fileName)
	checkError(err)
	return string(file)
}
