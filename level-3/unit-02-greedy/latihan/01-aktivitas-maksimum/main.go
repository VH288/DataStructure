package main

import "fmt"

func main() {
	intervals := [][2]int{{1, 3}, {2, 5}, {3, 4}, {4, 7}}
	fmt.Println(MaxActivities(intervals))
}
