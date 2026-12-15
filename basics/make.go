package main

import "fmt"

func main() {

	// creating slice using predefined array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]
	fmt.Println("Array Slice:", slice)

	// creating slice using slice literal: elements are known at compile time
	literal := []int{10, 20, 30, 40, 50}
	fmt.Println("Slice Literal:", literal)

	// creating slice using zero value: dynamic runtime operations
	var zero []int
	fmt.Println("Slice Zero:", zero)

	// creating slice using make function: len and cap are specified
	makeslice := make([]int, 3, 5)
	fmt.Println("Slice Make:", makeslice)
	fmt.Printf("Length: %d | Capacity: %d\n", len(makeslice), cap(makeslice))

	// append func

	var s []int
	printSlice(s)

	// append works on nil slices.
	s = append(s, 0)
	printSlice(s)

	// The slice grows as needed.
	s = append(s, 1)
	printSlice(s)

	// We can add more than one element at a time.
	s = append(s, 2, 3, 4)
	printSlice(s)
}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}
