package main

import "fmt"

type Student struct {
	name string
}

func (s Student) getName() string {
	return s.name
}
func main() {
	student := Student{"ryan"}
	var em = student.getName()
	fmt.Println(em)
}
