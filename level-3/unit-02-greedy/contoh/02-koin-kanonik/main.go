package main

import "fmt"

func main() {
	denominations := [...]int{25, 10, 5, 1}
	amount := 41
	remaining := amount
	var coins []int
	for _, value := range denominations {
		for remaining >= value {
			coins = append(coins, value)
			remaining -= value
		}
	}

	fmt.Printf("koin untuk %d: %v\n", amount, coins)
}
