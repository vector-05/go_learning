package main

import (
	"fmt"
)

func split(sum int) (x, y int) {
	// return values are named, so we can just assign to them
	x = sum / 2
	y = sum - x
	return
}

func main() {
	fmt.Println(split(105))
}