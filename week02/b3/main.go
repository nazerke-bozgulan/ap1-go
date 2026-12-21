package main

import "fmt"

func main() {
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	names := []string{"aigerim", "daniyar", "timur"}
	for _, name := range names {
		v, ok := scores[name]
		if !ok {
			fmt.Println(name, "no such student")
		} else if v == 0 {
			fmt.Println(name, "score 0 (present)")
		} else {
			fmt.Println(name, "score", v)
		}
	}
}
