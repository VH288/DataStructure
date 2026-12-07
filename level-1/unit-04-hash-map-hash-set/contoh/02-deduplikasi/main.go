package main

import "fmt"

func main() {
	nums := []int{3, 1, 3, 2, 1}
	set := make(map[int]struct{})
	var unik []int
	for _, x := range nums {
		if _, ada := set[x]; ada {
			continue
		}
		set[x] = struct{}{}
		unik = append(unik, x)
	}

	fmt.Println(unik)
}
