package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	z := float64(1)
	turns := 10
	
	for turns > 0 {
		prev := z
		z -= ( ((z * z) - x) / (2 * z) )
		turns -= 1
		
		delta := z - prev
		if math.Abs(delta) < 1e-10 {
			break	
		}
	}
	
	return z
}

func main() {
	fmt.Println(Sqrt(10))
}
