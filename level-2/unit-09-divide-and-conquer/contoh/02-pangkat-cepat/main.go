package main

import "fmt"

func main() {
	const base, exp = 2, 10
	factor, remaining := int64(base), exp
	result := int64(1)

	for remaining > 0 {
		if remaining%2 != 0 {
			result *= factor
		}
		remaining /= 2
		if remaining > 0 {
			factor *= factor
		}
	}

	fmt.Printf("%d^%d = %d\n", base, exp, result)
}
