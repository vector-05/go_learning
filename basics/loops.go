package main

import "fmt"

func for_loop() {
	for i := 0; i < 10; i += 2 {
		fmt.Println(i)
	}
	fmt.Println("For Loop finished")
}

func while_loop() {
	j := 0
	for j < 100 {
		j = j + 10
		fmt.Println(j)
	}
	fmt.Println("While Loop finished")
}

func forever_loop() {
	k := 10
	for {
		k = k + 10
		fmt.Println(k)
		if k >= 100 {
			break
		}
	}
	fmt.Println("Forever Loop finished at:",k)
}

func main() {
	fmt.Println("Loops in Golang")
	for_loop()
	while_loop()
	forever_loop()
}