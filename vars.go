package main

import (
	"fmt"
)

var c, python, java bool
var cpp, rust, js = false, 55, "yo"
func main() {
	// all undefined variables are initialized to their zero value
	var i int
	var j int = 2
	k := 3
	fmt.Println(i, c, python, java)
	fmt.Println(j, cpp, rust, js)
	fmt.Println(k)
}