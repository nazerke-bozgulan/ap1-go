package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func main() {
	c := catalog.New()
	c.Add(catalog.Book{ID: 1, Title: "First", Author: "A", Year: 2001})
	c.Add(catalog.Book{ID: 2, Title: "Second", Author: "B", Year: 2002})
	c.Add(catalog.Book{ID: 3, Title: "Third", Author: "C", Year: 2003})

	fmt.Println(c.Remove(2))
	fmt.Println(c.Len())

	b, err := c.FindByID(3)
	fmt.Println(b, err)

	_, err = c.FindByID(2)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	err = c.Remove(42)
	fmt.Println(err)
}
