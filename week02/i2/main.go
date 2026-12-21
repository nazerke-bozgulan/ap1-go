package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func byAuthor(books []Book) map[string][]Book {
	res := map[string][]Book{}
	for _, b := range books {
		res[b.Author] = append(res[b.Author], b)
	}
	return res
}

func main() {
	books := []Book{
		{ID: 1, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 2, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
	}
	groups := byAuthor(books)
	for _, b := range groups["Alex Edwards"] {
		fmt.Println(b.Title)
	}
}
