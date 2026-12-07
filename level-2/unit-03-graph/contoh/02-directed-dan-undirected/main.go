package main

import "fmt"

func main() {
	// Baris adalah asal, kolom adalah tujuan.
	directed := [2][2]int{{0, 1}, {0, 0}}
	undirected := [2][2]int{{0, 1}, {1, 0}}

	fmt.Println("directed (0 → 1):")
	for _, row := range directed {
		fmt.Println(row)
	}

	fmt.Println("undirected (0 ↔ 1):")
	for _, row := range undirected {
		fmt.Println(row)
	}
}
