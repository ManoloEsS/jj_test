package main

import "fmt"

// A hello world program
//
// This is the best implementation of this program to ever exist.

func main() {
	print("Hello, world!")
	print("Goodbye, world!")
}

// a function that prints a message
func print(m string) {
	fmt.Println(m)
}
