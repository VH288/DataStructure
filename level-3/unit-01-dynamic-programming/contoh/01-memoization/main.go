package main

import "fmt"

func fib(n int, memo map[int]int64) int64 {
	if n < 2 {
		return int64(n)
	}
	if nilai, ada := memo[n]; ada {
		return nilai
	}
	memo[n] = fib(n-1, memo) + fib(n-2, memo)
	return memo[n]
}

func main() {
	fmt.Println(fib(10, make(map[int]int64)))
}
