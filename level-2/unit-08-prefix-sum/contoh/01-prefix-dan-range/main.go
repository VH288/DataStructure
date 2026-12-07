package main

import "fmt"

func main() {
	nums := []int{2, 4, 1, 3}
	prefix := make([]int, len(nums)+1)
	for i, value := range nums {
		prefix[i+1] = prefix[i] + value
	}

	l, r := 1, 3
	fmt.Println("prefix:", prefix)
	fmt.Printf("jumlah range %d..%d: %d\n", l, r, prefix[r+1]-prefix[l])
}
