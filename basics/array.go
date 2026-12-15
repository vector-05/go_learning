package main

import "fmt"

func main() {
	a := [10]int{}

	for i:= 0; i < len(a); i++ {
		a[i] = i * i
	}

	fmt.Println("Array: ", a)
	fmt.Println("Array Elements:")

	for j := 0; j < len(a); j++ {
		fmt.Println(a[j])
	}
}