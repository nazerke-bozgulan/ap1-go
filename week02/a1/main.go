package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func main() {
	c := catalog.New()
	c.Add(catalog.Book{ID: 1, Title: "Old title", Author: "Someone", Year: 2020})

	err := c.Rename(1, "New title")
	fmt.Println(err)
	b, _ := c.FindByID(1)
	fmt.Println(b)

	err = c.Rename(42, "Nothing")
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))
}
