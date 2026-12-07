package main

import "fmt"

func main() {
	matrix := [][]int{{1, 2}, {3, 4}}
	p := make([][]int, len(matrix)+1)
	p[0] = make([]int, len(matrix[0])+1)
	for i, row := range matrix {
		p[i+1] = make([]int, len(row)+1)
		for j, value := range row {
			p[i+1][j+1] = value + p[i][j+1] + p[i+1][j] - p[i][j]
		}
	}

	rectangleSum := func(r1, c1, r2, c2 int) int {
		return p[r2+1][c2+1] - p[r1][c2+1] - p[r2+1][c1] + p[r1][c1]
	}
	fmt.Println("jumlah seluruh matriks:", rectangleSum(0, 0, 1, 1))
	fmt.Println("jumlah baris kedua:", rectangleSum(1, 0, 1, 1))
}
