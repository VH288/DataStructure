package main

import "fmt"

func main() {
	const length = 3
	path := make([]byte, 0, length)
	var results []string

	var visit func()
	visit = func() {
		if len(path) == length {
			results = append(results, string(path))
			return
		}
		for _, digit := range [2]byte{'0', '1'} {
			if digit == '1' && len(path) > 0 && path[len(path)-1] == '1' {
				continue
			}
			path = append(path, digit)
			visit()
			path = path[:len(path)-1]
		}
	}

	visit()
	fmt.Println(results)
}
