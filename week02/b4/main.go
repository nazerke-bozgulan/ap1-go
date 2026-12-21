package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func main() {
	books := []Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Learning Go", Author: "Jon Bodner", Year: 2022},
		{ID: 4, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017},
	}
	byYear := map[int]int{}
	for _, b := range books {
		byYear[b.Year]++
	}
	fmt.Println(byYear)
	fmt.Println("books from 2022:", byYear[2022])
}
