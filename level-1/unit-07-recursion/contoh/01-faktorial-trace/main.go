package main

import "fmt"

func traceFactorial(n int) int {
	fmt.Println("panggil:", n)
	result := 1
	if n > 1 {
		result = n * traceFactorial(n-1)
	}
	fmt.Printf("kembali dari %d: %d\n", n, result)
	return result
}

func main() {
	result := traceFactorial(4)
	fmt.Println("faktorial:", result)
}
