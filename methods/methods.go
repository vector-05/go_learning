package main

import "fmt"

type student struct {
	id int
	name string
}

func (s student) getName() string {
	return s.name
}

func getId(s student) int {
	return s.id
}

func main() {
	// methods are functions associated with a type
	// they act as class methods in other languages

	s1 := student{id: 1, name: "John"}
	fmt.Println(s1.getName())

	fmt.Println(getId(s1))
}