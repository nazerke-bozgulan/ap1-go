package main

import "fmt"

type Member struct {
	ID          int
	Name, Email string
}

func main() {
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@mail.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@mail.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)
}
