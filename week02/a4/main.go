package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type SliceCatalog struct {
	books []catalog.Book
}

func (s *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

func main() {
	sc := &SliceCatalog{books: []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
	}}
	show(sc, 2)
	show(sc, 42)
}
