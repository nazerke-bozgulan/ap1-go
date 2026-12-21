package main

import (
	"catalogapp/catalog"
	"fmt"
)

func main() {
	c := catalog.New()
	c.Add(catalog.Book{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})
	c.Add(catalog.Book{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022})
	c.Add(catalog.Book{ID: 3, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})
	c.Add(catalog.Book{ID: 4, Title: "Learning Python", Author: "Mark Lutz", Year: 2013})

	for _, b := range c.Search("GO") {
		fmt.Println(b)
	}
	fmt.Println(len(c.Search("rust")))
}
