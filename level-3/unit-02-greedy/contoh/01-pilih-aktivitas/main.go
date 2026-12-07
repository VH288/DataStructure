package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	intervals := [][2]int{{1, 3}, {2, 5}, {3, 4}, {4, 7}}
	slices.SortFunc(intervals, func(a, b [2]int) int {
		return cmp.Compare(a[1], b[1])
	})

	var selected [][2]int
	var end int
	for _, interval := range intervals {
		if len(selected) == 0 || interval[0] >= end {
			selected = append(selected, interval)
			end = interval[1]
		}
	}

	fmt.Println("aktivitas terpilih:", selected)
	fmt.Println("jumlah:", len(selected))
}
