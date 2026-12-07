package main

import "fmt"

func main() {
	arrivals := []int{1, 2, 5}
	departures := []int{4, 3, 6}
	fmt.Println(MinPlatforms(arrivals, departures))
}
