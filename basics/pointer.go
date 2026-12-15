package main

import "fmt"

func main() {

	value := 15
	value_pointer := &value

	fmt.Println("Value:", value)
	fmt.Println("Pointer:", value_pointer)
	fmt.Println("Value from Pointer:", *value_pointer)

	*value_pointer = 20
	fmt.Println("Updated Value:", value)

}