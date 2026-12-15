package main

import "fmt"

type student struct {
	id int
	name string
}

func (s *student) Name() string {
	return "Hello, " + s.name
}

func (s *student) Id() int {
	return s.id + 10
}

func main() {

	s1 := student{id: 1, name: "John"}
	fmt.Println(s1.Name())
	fmt.Println(s1.Id())

}