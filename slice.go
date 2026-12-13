package main

import "fmt"

func main() {

	nums := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("Array:%v | Length: %d\n", nums, len(nums))

	 // static array: fixed size
	// a: slice of nums
	a := nums[3:7]
	fmt.Printf("Slice a: %v | Slice length: %d | Slice capacity: %d\n", a, len(a), cap(a))

	// b: slice of a
	b := a[1:3]
	fmt.Printf("Slice b: %v | Slice length: %d | Slice capacity: %d\n", b, len(b), cap(b))

	// changing element of b
	b[0] = 100
	fmt.Println("After changing b[0] to 100")
	fmt.Printf("Slice a: %v | Slice length: %d | Slice capacity: %d\n", a, len(a), cap(a))
	fmt.Printf("Slice b: %v | Slice length: %d | Slice capacity: %d\n", b, len(b), cap(b))
	fmt.Printf("Array nums: %v | Length: %d\n", nums, len(nums))

	// slice literals

	primes := []int{2, 3, 5, 7, 11, 13}		// slice of array: dynamically sized
	fmt.Printf("Slice primes: %v | Slice length: %d | Slice capacity: %d\n", primes, len(primes), cap(primes))

	// nil slice
	n := []int{}
	fmt.Printf("Slice n: %v | Slice length: %d | Slice capacity: %d\n", n, len(n), cap(n))
}