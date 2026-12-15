package main

import "fmt"

func main() {

	// range in go

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println("Range in Go")
	for index, value := range nums {
		fmt.Printf("Index: %d | Value: %d\n", index, value)
	}

	// omitting parameter

	fmt.Println("Omitting index")
	for _, value := range nums {
		fmt.Printf("Value: %d\n", value)
	}

	fmt.Println("Omitting value")
	for index := range nums {
		fmt.Printf("Index: %d\n", index)
	}

}