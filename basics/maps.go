package main

import "fmt"

func main() {

	// maps in Go

	map1 := make(map[int]int)

	map1[2] = 20
	map1[3] = 30
	map1[4] = 40

	fmt.Println("Map:", map1)

	delete(map1, 3)
	fmt.Println("Map after deleting key 3:", map1)

	key, val := map1[4]
	fmt.Printf("Key: %d | Value: %v\n", key, val)

}