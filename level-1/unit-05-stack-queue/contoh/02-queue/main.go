package main

import "fmt"

func main() {
	var data []int
	data = append(data, 10)
	data = append(data, 20)

	for head := range data {
		fmt.Println(data[head])
	}
}
